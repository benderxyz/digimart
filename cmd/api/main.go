package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	pb "github.com/benderrr/digimart/api/proto"
	"github.com/benderrr/digimart/internal/config"
	"github.com/benderrr/digimart/internal/event"
	"github.com/benderrr/digimart/internal/handler"
	grpchandler "github.com/benderrr/digimart/internal/grpc"
	"github.com/benderrr/digimart/internal/metrics"
	"github.com/benderrr/digimart/internal/middleware"
	"github.com/benderrr/digimart/internal/repository"
	"github.com/benderrr/digimart/internal/service"
	"github.com/benderrr/digimart/internal/worker"
	_ "github.com/lib/pq"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	logger := log.New(os.Stdout, "[digimart] ", log.LstdFlags|log.Lshortfile)
	logger.Printf("starting server in %s environment", cfg.App.Environment)

	db, err := initDatabase(cfg, logger)
	if err != nil {
		logger.Fatalf("failed to initialize database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		logger.Fatalf("database ping failed: %v", err)
	}
	logger.Println("database connection established")

	redisClient := initRedis(cfg, logger)
	defer redisClient.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := redisClient.Ping(ctx).Err(); err != nil {
		logger.Fatalf("redis ping failed: %v", err)
	}
	logger.Println("redis connection established")

	appMetrics := metrics.NewMetrics()

	productRepo := repository.NewPostgresProductRepository(db)
	orderRepo := repository.NewPostgresOrderRepository(db)

	productCache := service.NewProductCache(redisClient, 5*time.Minute)

	productService := service.NewProductService(productRepo, productCache)
	orderService := service.NewOrderService(orderRepo, productRepo)

	productHandler := handler.NewProductHandler(productService)
	orderHandler := handler.NewOrderHandler(orderService)
	healthHandler := handler.NewHealthHandler(db, redisClient)

	webhookRepo := repository.NewPostgresWebhookRepository(db)
	webhookService := service.NewWebhookService(webhookRepo, logger)
	webhookHandler := handler.NewWebhookHandler(webhookService, logger)

	eventBus := event.NewEventBus()
	orderEventHandler := handler.NewOrderEventHandler(logger)
	webhookEventHandler := handler.NewWebhookEventHandler(logger)

	eventBus.Subscribe(event.OrderCreated, orderEventHandler.HandleOrderCreated)
	eventBus.Subscribe(event.OrderConfirmed, orderEventHandler.HandleOrderConfirmed)
	eventBus.Subscribe(event.OrderCancelled, orderEventHandler.HandleOrderCancelled)
	eventBus.Subscribe(event.WebhookDelivery, webhookEventHandler.HandleWebhookDelivery)

	workerPool := worker.NewPool(5, 100, eventBus.Publish, logger)
	workerPool.Start()

	mux := http.NewServeMux()

	mux.HandleFunc("/health/live", healthHandler.Liveness)
	mux.HandleFunc("/health/ready", healthHandler.Readiness)

	mux.Handle("/metrics", promhttp.Handler())

	mux.HandleFunc("/api/products", productHandler.ListProducts)
	mux.HandleFunc("/api/products/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			productHandler.GetProduct(w, r)
		case http.MethodPut:
			productHandler.UpdateProduct(w, r)
		case http.MethodDelete:
			productHandler.DeleteProduct(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/api/products", productHandler.CreateProduct)

	mux.HandleFunc("/api/orders", orderHandler.CreateOrder)
	mux.HandleFunc("/api/orders/", func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/confirm"):
			orderHandler.ConfirmOrder(w, r)
		case strings.HasSuffix(r.URL.Path, "/cancel"):
			orderHandler.CancelOrder(w, r)
		default:
			orderHandler.GetOrder(w, r)
		}
	})
	mux.HandleFunc("/api/users/", orderHandler.ListOrdersByUser)

	mux.HandleFunc("/api/webhooks/process/pending", webhookHandler.HandleProcessPending)
	mux.HandleFunc("/api/webhooks/process/retry", webhookHandler.HandleProcessRetry)

	var httpHandler http.Handler = mux
	httpHandler = middleware.LoggingMiddleware(logger, httpHandler)
	httpHandler = middleware.RecoveryMiddleware(logger, httpHandler)
	httpHandler = middleware.MetricsMiddleware(appMetrics)(httpHandler)
	httpHandler = middleware.CORSMiddleware(httpHandler)

	server := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      httpHandler,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	serverErrors := make(chan error, 1)

	go func() {
		logger.Printf("HTTP server listening on port %s", cfg.Server.Port)
		serverErrors <- server.ListenAndServe()
	}()

	grpcServer := grpc.NewServer()
	productServer := grpchandler.NewProductServer(productService, logger)
	pb.RegisterProductServiceServer(grpcServer, productServer)
	reflection.Register(grpcServer)

	go func() {
		grpcPort := "50051"
		logger.Printf("gRPC server listening on port %s", grpcPort)
		lis, err := net.Listen("tcp", ":"+grpcPort)
		if err != nil {
			logger.Fatalf("failed to listen gRPC: %v", err)
		}
		if err := grpcServer.Serve(lis); err != nil {
			logger.Fatalf("failed to serve gRPC: %v", err)
		}
	}()

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		if err != http.ErrServerClosed {
			logger.Fatalf("server error: %v", err)
		}

	case sig := <-shutdown:
		logger.Printf("shutdown signal received: %v", sig)

		logger.Println("stopping gRPC server...")
		grpcServer.GracefulStop()

		logger.Println("stopping worker pool...")
		workerPool.Stop()

		ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			logger.Printf("graceful shutdown failed: %v", err)
			if err := server.Close(); err != nil {
				logger.Fatalf("server close failed: %v", err)
			}
		}

		logger.Println("server stopped gracefully")
	}
}

func initDatabase(cfg *config.Config, logger *log.Logger) (*sql.DB, error) {
	db, err := sql.Open("postgres", cfg.Database.DSN())
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db.SetMaxOpenConns(cfg.Database.MaxOpenConns)
	db.SetMaxIdleConns(cfg.Database.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.Database.MaxLifetime)

	return db, nil
}

func initRedis(cfg *config.Config, logger *log.Logger) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:         cfg.Redis.Addr(),
		Password:     cfg.Redis.Password,
		DB:           cfg.Redis.DB,
		PoolSize:     cfg.Redis.PoolSize,
		MinIdleConns: cfg.Redis.MinIdleConns,
	})
}
