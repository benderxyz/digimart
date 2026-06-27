//go:build integration

package integration

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/benderrr/digimart/internal/handler"
	"github.com/benderrr/digimart/internal/repository"
	"github.com/benderrr/digimart/internal/service"
	"github.com/redis/go-redis/v9"
	_ "github.com/lib/pq"
)

func TestProductAPI_Integration(t *testing.T) {
	// Инициализация тестовой БД
	db, err := initTestDB()
	if err != nil {
		t.Fatalf("failed to init test db: %v", err)
	}
	defer db.Close()

	// Очистка БД перед тестами
	if err := cleanDB(db); err != nil {
		t.Fatalf("failed to clean db: %v", err)
	}

	// Инициализация Redis
	redisClient := initTestRedis()
	defer redisClient.Close()

	// Инициализация компонентов
	productRepo := repository.NewPostgresProductRepository(db)
	productCache := service.NewProductCache(redisClient, 5*time.Minute)
	productService := service.NewProductService(productRepo, productCache)
	productHandler := handler.NewProductHandler(productService)

	t.Run("CreateProduct", func(t *testing.T) {
		body := map[string]interface{}{
			"title":       "Test Template",
			"description": "Test Description",
			"price":       99.99,
			"category":    "templates",
			"author_id":   1,
			"file_url":    "https://example.com/template.zip",
		}
		jsonBody, _ := json.Marshal(body)

		req := httptest.NewRequest(http.MethodPost, "/api/products", bytes.NewReader(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		productHandler.CreateProduct(w, req)

		if w.Code != http.StatusCreated {
			t.Errorf("expected status %d, got %d", http.StatusCreated, w.Code)
		}

		var response map[string]interface{}
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}

		if response["title"] != "Test Template" {
			t.Errorf("expected title 'Test Template', got %v", response["title"])
		}
	})

	t.Run("GetProduct", func(t *testing.T) {
		// Сначала создаем продукт
		productID := createTestProduct(t, db)

		req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/products/%d", productID), nil)
		w := httptest.NewRecorder()

		productHandler.GetProduct(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
		}

		var response map[string]interface{}
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}

		if response["title"] != "Integration Test Product" {
			t.Errorf("expected title 'Integration Test Product', got %v", response["title"])
		}
	})

	t.Run("ListProducts", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/products?limit=10&offset=0", nil)
		w := httptest.NewRecorder()

		productHandler.ListProducts(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
		}

		var response map[string]interface{}
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}

		products, ok := response["products"].([]interface{})
		if !ok {
			t.Fatal("expected products array in response")
		}

		if len(products) == 0 {
			t.Error("expected at least one product")
		}
	})

	t.Run("UpdateProduct", func(t *testing.T) {
		productID := createTestProduct(t, db)

		body := map[string]interface{}{
			"title":       "Updated Template",
			"description": "Updated Description",
			"price":       149.99,
			"category":    "templates",
			"is_active":   true,
		}
		jsonBody, _ := json.Marshal(body)

		req := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/products/%d", productID), bytes.NewReader(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		productHandler.UpdateProduct(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
		}
	})

	t.Run("DeleteProduct", func(t *testing.T) {
		productID := createTestProduct(t, db)

		req := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/products/%d", productID), nil)
		w := httptest.NewRecorder()

		productHandler.DeleteProduct(w, req)

		if w.Code != http.StatusNoContent {
			t.Errorf("expected status %d, got %d", http.StatusNoContent, w.Code)
		}
	})
}

func initTestDB() (*sql.DB, error) {
	host := os.Getenv("POSTGRES_HOST")
	if host == "" {
		host = "localhost"
	}
	port := os.Getenv("POSTGRES_PORT")
	if port == "" {
		port = "5432"
	}
	user := os.Getenv("POSTGRES_USER")
	if user == "" {
		user = "test"
	}
	password := os.Getenv("POSTGRES_PASSWORD")
	if password == "" {
		password = "test"
	}
	dbname := os.Getenv("POSTGRES_DB")
	if dbname == "" {
		dbname = "test"
	}

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}

func initTestRedis() *redis.Client {
	host := os.Getenv("REDIS_HOST")
	if host == "" {
		host = "localhost"
	}
	port := os.Getenv("REDIS_PORT")
	if port == "" {
		port = "6379"
	}

	return redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%s", host, port),
	})
}

func cleanDB(db *sql.DB) error {
	ctx := context.Background()
	tables := []string{"orders", "webhook_deliveries", "products", "users"}

	for _, table := range tables {
		if _, err := db.ExecContext(ctx, fmt.Sprintf("TRUNCATE TABLE %s CASCADE", table)); err != nil {
			return err
		}
	}

	return nil
}

func createTestProduct(t *testing.T, db *sql.DB) int64 {
	t.Helper()

	ctx := context.Background()
	var id int64
	err := db.QueryRowContext(ctx,
		`INSERT INTO products (title, description, price, category, author_id, file_url, is_active)
		 VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
		"Integration Test Product", "Test Description", 99.99, "templates", 1, "https://example.com/test.zip", true,
	).Scan(&id)

	if err != nil {
		t.Fatalf("failed to create test product: %v", err)
	}

	return id
}
