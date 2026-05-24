package product

import (
	"context"
	"errors"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	productpb "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/product/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

//go:generate mockgen -source=product.go -destination=mocks/product_mocks.go -package=mocks

type (
	Service interface {
		CreateProduct(ctx context.Context, product entity.Product) (sku uint32, err error)
		GetProduct(ctx context.Context, sku uint32) (entity.Product, error)
	}
)

var _ productpb.ProductServiceServer = (*productServer)(nil)

type productServer struct {
	productService Service
}

func NewProductServer(productService Service) *productServer {
	return &productServer{
		productService: productService,
	}
}

func (p *productServer) CreateProduct(ctx context.Context, req *productpb.CreateProductRequest) (*productpb.CreateProductResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "%v", err)
	}

	sku, err := p.productService.CreateProduct(ctx, entity.Product{
		Name:  req.GetName(),
		Price: req.GetPrice(),
	})

	if err != nil {
		return nil, p.handleError(err)
	}
	return &productpb.CreateProductResponse{Sku: sku}, nil
}

func (p *productServer) GetProduct(ctx context.Context, req *productpb.GetProductRequest) (*productpb.GetProductResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "%v", err)
	}

	product, err := p.productService.GetProduct(ctx, req.GetSku())
	if err != nil {
		return nil, p.handleError(err)
	}

	return &productpb.GetProductResponse{
		Name:  product.Name,
		Price: product.Price,
	}, nil
}

func (p *productServer) handleError(err error) error {
	switch {
	case errors.Is(err, entity.ErrProductNotFound):
		return status.Errorf(codes.NotFound, "product not found")
	default:
		return status.Errorf(codes.Internal, "%v", err)
	}
}
