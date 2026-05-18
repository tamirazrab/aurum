package v1

import (
	"context"
	"time"

	"github.com/ducnpdev/godev-kit/pkg/errutil"
	pb "github.com/ducnpdev/godev-kit/proto/gen/go/productv1"
	"github.com/ducnpdev/godev-kit/services/product/internal/entity"
	"github.com/ducnpdev/godev-kit/services/product/internal/usecase"
	"github.com/rs/zerolog"
)

// ProductHandler implements the gRPC ProductServiceServer interface.
type ProductHandler struct {
	pb.UnimplementedProductServiceServer
	productUseCase usecase.ProductUseCase
	logger         zerolog.Logger
}

func NewProductHandler(productUseCase usecase.ProductUseCase, logger zerolog.Logger) *ProductHandler {
	return &ProductHandler{productUseCase: productUseCase, logger: logger}
}

func (h *ProductHandler) CreateProduct(ctx context.Context, req *pb.CreateProductRequest) (*pb.ProductResponse, error) {
	product, err := h.productUseCase.Create(ctx, entity.CreateProductInput{
		Name: req.Name, 
    Description: req.Description, 
    Price: req.Price, 
    Stock: req.Stock,
	})
	if err != nil {
		return nil, errutil.ToGRPCStatus(err)
	}
	return toProductResponse(product), nil
}

func (h *ProductHandler) GetProduct(ctx context.Context, req *pb.GetProductRequest) (*pb.ProductResponse, error) {
	product, err := h.productUseCase.GetByID(ctx, req.ProductId)
	if err != nil {
		return nil, errutil.ToGRPCStatus(err)
	}
	return toProductResponse(product), nil
}

func (h *ProductHandler) ListProducts(ctx context.Context, req *pb.ListProductsRequest) (*pb.ListProductsResponse, error) {
	result, err := h.productUseCase.List(ctx, req.Page, req.PageSize)
	if err != nil {
		return nil, errutil.ToGRPCStatus(err)
	}

	products := make([]*pb.ProductResponse, len(result.Products))
	for i, p := range result.Products {
		products[i] = toProductResponse(&p)
	}

	return &pb.ListProductsResponse{
		Products:   products,
		TotalCount: result.TotalCount,
		Page:       result.Page,
		TotalPages: result.TotalPages,
	}, nil
}

func (h *ProductHandler) UpdateProduct(ctx context.Context, req *pb.UpdateProductRequest) (*pb.ProductResponse, error) {
	product, err := h.productUseCase.Update(ctx, entity.UpdateProductInput{
		ID: req.ProductId, Name: req.Name, Description: req.Description, Price: req.Price, Stock: req.Stock,
	})
	if err != nil {
		return nil, errutil.ToGRPCStatus(err)
	}
	return toProductResponse(product), nil
}

func (h *ProductHandler) DeleteProduct(ctx context.Context, req *pb.DeleteProductRequest) (*pb.EmptyResponse, error) {
	if err := h.productUseCase.Delete(ctx, req.ProductId); err != nil {
		return nil, errutil.ToGRPCStatus(err)
	}
	return &pb.EmptyResponse{}, nil
}

func toProductResponse(p *entity.Product) *pb.ProductResponse {
	return &pb.ProductResponse{
		Id: p.ID, Name: p.Name, Description: p.Description,
		Price: p.Price, Stock: p.Stock,
		CreatedAt: p.CreatedAt.Format(time.RFC3339),
		UpdatedAt: p.UpdatedAt.Format(time.RFC3339),
	}
}
