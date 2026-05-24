package grpc

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/port"
	"github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/product/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

//go:generate mockgen -destination=mocks/product_client_mocks.go -package=mocks github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/product/v1 ProductServiceClient

type productClient struct {
	client product.ProductServiceClient
}

func NewProductClient(client product.ProductServiceClient) *productClient {
	return &productClient{
		client: client,
	}
}

func (p *productClient) GetProductInfo(ctx context.Context, sku uint32) (*port.ProductInfo, error) {
	resp, err := p.client.GetProduct(ctx, &product.GetProductRequest{
		Sku: sku,
	})

	if err != nil {
		st, ok := status.FromError(err)
		if !ok {
			return nil, err
		}

		switch st.Code() {
		case codes.NotFound:
			return nil, port.ErrProductNotFound
		default:
			return nil, err
		}
	}

	return &port.ProductInfo{
		Name:  resp.GetName(),
		Price: resp.GetPrice(),
	}, nil
}
