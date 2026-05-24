package product

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
)

//go:generate mockgen -source=product.go -destination=mocks/product_mocks.go -package=mocks

type (
	productRepository interface {
		AddProduct(ctx context.Context, product entity.Product) (sku uint32, err error)
		GetProduct(ctx context.Context, sku uint32) (product entity.Product, err error)
	}
)

type productService struct {
	productRepository productRepository
}

func NewProductService(productRepository productRepository) *productService {
	return &productService{
		productRepository: productRepository,
	}
}

func (p *productService) CreateProduct(ctx context.Context, product entity.Product) (sku uint32, err error) {
	return p.productRepository.AddProduct(ctx, product)
}

func (p *productService) GetProduct(ctx context.Context, sku uint32) (entity.Product, error) {
	return p.productRepository.GetProduct(ctx, sku)
}
