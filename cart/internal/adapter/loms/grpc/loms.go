package grpc

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/port"
	lomspb "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/loms/v1"
	stockspb "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/stocks/v1"
)

//go:generate mockgen -destination=mocks/loms_client_mocks.go -package=mocks github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/loms/v1 LomsClient
//go:generate mockgen -destination=mocks/stocks_client_mocks.go -package=mocks github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/stocks/v1 StocksClient

type lomsClienet struct {
	lomsClient   lomspb.LomsClient
	stocksClient stockspb.StocksClient
}

func NewLOMSClient(lomsClient lomspb.LomsClient, stocksClient stockspb.StocksClient) *lomsClienet {
	return &lomsClienet{
		lomsClient:   lomsClient,
		stocksClient: stocksClient,
	}
}

func (l *lomsClienet) GetStocks(ctx context.Context, sku uint32) (uint64, error) {
	resp, err := l.stocksClient.GetStock(ctx, &stockspb.GetStockRequest{
		Sku: sku,
	})
	if err != nil {
		return 0, err
	}
	return resp.GetCount(), nil
}

func (l *lomsClienet) CreateOrder(ctx context.Context, userID int64, items []port.Item) (int64, error) {
	orderItems := make([]*lomspb.Item, len(items))
	for i, item := range items {
		orderItems[i] = &lomspb.Item{
			Sku:   item.SKU,
			Count: item.Count,
		}
	}

	resp, err := l.lomsClient.CreateOrder(ctx, &lomspb.CreateOrderRequest{
		UserId: userID,
		Items:  orderItems,
	})

	if err != nil {
		return 0, err
	}
	return resp.GetOrderId(), nil
}
