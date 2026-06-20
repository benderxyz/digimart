package grpc

import (
	"context"
	"log"

	pb "github.com/benderrr/digimart/api/proto"
	"github.com/benderrr/digimart/internal/domain"
	"github.com/benderrr/digimart/internal/service"
)

type ProductServer struct {
	pb.UnimplementedProductServiceServer
	service *service.ProductService
	logger  *log.Logger
}

func NewProductServer(service *service.ProductService, logger *log.Logger) *ProductServer {
	return &ProductServer{
		service: service,
		logger:  logger,
	}
}

func (s *ProductServer) GetProduct(ctx context.Context, req *pb.GetProductRequest) (*pb.Product, error) {
	s.logger.Printf("gRPC GetProduct called: id=%d", req.Id)

	product, err := s.service.GetProduct(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return s.domainToProto(product), nil
}

func (s *ProductServer) ListProducts(ctx context.Context, req *pb.ListProductsRequest) (*pb.ListProductsResponse, error) {
	s.logger.Printf("gRPC ListProducts called: limit=%d, offset=%d, category=%s", req.Limit, req.Offset, req.Category)

	filter := domain.ProductFilter{
		Limit:    int(req.Limit),
		Offset:   int(req.Offset),
		Category: req.Category,
		MinPrice: req.MinPrice,
		MaxPrice: req.MaxPrice,
	}

	products, total, err := s.service.ListProducts(ctx, filter)
	if err != nil {
		return nil, err
	}

	pbProducts := make([]*pb.Product, len(products))
	for i, p := range products {
		pbProducts[i] = s.domainToProto(p)
	}

	return &pb.ListProductsResponse{
		Products: pbProducts,
		Total:    int32(total),
	}, nil
}

func (s *ProductServer) CreateProduct(ctx context.Context, req *pb.CreateProductRequest) (*pb.Product, error) {
	s.logger.Printf("gRPC CreateProduct called: title=%s", req.Title)

	product := &domain.Product{
		Title:       req.Title,
		Description: req.Description,
		Price:       req.Price,
		Category:    req.Category,
		AuthorID:    req.AuthorId,
		FileURL:     req.FileUrl,
		IsActive:    true,
	}

	err := s.service.CreateProduct(ctx, product)
	if err != nil {
		return nil, err
	}

	return s.domainToProto(product), nil
}

func (s *ProductServer) UpdateProduct(ctx context.Context, req *pb.UpdateProductRequest) (*pb.Product, error) {
	s.logger.Printf("gRPC UpdateProduct called: id=%d", req.Id)

	product := &domain.Product{
		ID:          req.Id,
		Title:       req.Title,
		Description: req.Description,
		Price:       req.Price,
		Category:    req.Category,
		IsActive:    req.IsActive,
	}

	err := s.service.UpdateProduct(ctx, product)
	if err != nil {
		return nil, err
	}

	updated, err := s.service.GetProduct(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return s.domainToProto(updated), nil
}

func (s *ProductServer) DeleteProduct(ctx context.Context, req *pb.DeleteProductRequest) (*pb.DeleteProductResponse, error) {
	s.logger.Printf("gRPC DeleteProduct called: id=%d", req.Id)

	err := s.service.DeleteProduct(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return &pb.DeleteProductResponse{
		Success: true,
	}, nil
}

func (s *ProductServer) domainToProto(p *domain.Product) *pb.Product {
	return &pb.Product{
		Id:          p.ID,
		Title:       p.Title,
		Description: p.Description,
		Price:       p.Price,
		Category:    p.Category,
		AuthorId:    p.AuthorID,
		FileUrl:     p.FileURL,
		IsActive:    p.IsActive,
		CreatedAt:   p.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:   p.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}
}
