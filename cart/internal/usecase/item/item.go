package item

import (
	"context"
	"errors"
	"fmt"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/port"
)

//go:generate mockgen -source=item.go -destination=mocks/item_mocks.go -package=mocks

type (
	cartRepository interface {
		AddItem(ctx context.Context, userID int64, sku, count uint32) error
		DeleteItem(ctx context.Context, userID int64, sku uint32) error
	}

	productClient interface {
		GetProductInfo(ctx context.Context, sku uint32) (*port.ProductInfo, error)
	}

	lomsClient interface {
		GetStocks(ctx context.Context, sku uint32) (uint64, error)
	}
)

type itemService struct {
	cartRepository cartRepository
	productClient  productClient
	lomsClient     lomsClient
}

func NewItemService(
	cartRepository cartRepository,
	productClient productClient,
	lomsClient lomsClient) *itemService {
	return &itemService{
		cartRepository: cartRepository,
		productClient:  productClient,
		lomsClient:     lomsClient,
	}
}

func (i *itemService) AddItem(ctx context.Context, userID int64, sku, count uint32) error {
	_, err := i.productClient.GetProductInfo(ctx, sku)

	if err != nil {
		switch {
		case errors.Is(err, port.ErrProductNotFound):
			return fmt.Errorf("get product info error: %w", entity.ErrProductNotFound)
		default:
			return err
		}
	}

	available, err := i.lomsClient.GetStocks(ctx, sku)
	if err != nil {
		return err
	}

	if uint64(count) > available {
		return fmt.Errorf("insufficient stock, requested %d, got %d: %w",
			count,
			available,
			entity.ErrInsufficientStock,
		)
	}

	return i.cartRepository.AddItem(ctx, userID, sku, count)
}

func (i *itemService) DeleteItem(ctx context.Context, userID int64, sku uint32) error {
	return i.cartRepository.DeleteItem(ctx, userID, sku)
}
