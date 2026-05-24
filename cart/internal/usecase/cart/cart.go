package cart

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/port"
)

//go:generate mockgen -source=cart.go -destination=mocks/cart_mocks.go -package=mocks

type (
	cartRepository interface {
		DeleteItemsByUserID(ctx context.Context, userID int64) error
		GetItemsByUserID(ctx context.Context, userID int64) ([]entity.OrderItem, error)
	}

	productClient interface {
		GetProductInfo(ctx context.Context, sku uint32) (*port.ProductInfo, error)
	}

	lomsClient interface {
		CreateOrder(ctx context.Context, userID int64, items []port.Item) (int64, error)
	}
)

type cartService struct {
	cartRepository cartRepository
	productClient  productClient
	lomsClient     lomsClient
}

func NewCartService(
	cartRepository cartRepository,
	productClient productClient,
	lomsClient lomsClient) *cartService {
	return &cartService{
		cartRepository: cartRepository,
		productClient:  productClient,
		lomsClient:     lomsClient,
	}
}

func (c *cartService) ListCart(ctx context.Context, userID int64) (items []entity.OrderItem, totalPrice uint32, err error) {
	items, err = c.cartRepository.GetItemsByUserID(ctx, userID)
	if err != nil {
		return nil, 0, err
	}

	totalPrice = 0
	for i := range items {
		prodInfo, err := c.productClient.GetProductInfo(ctx, items[i].SKU)
		if err != nil {
			return nil, 0, err
		}
		totalPrice += prodInfo.Price * items[i].Count
		items[i].Name = prodInfo.Name
		items[i].Price = prodInfo.Price
	}
	return items, totalPrice, nil
}

func (c *cartService) ClearCart(ctx context.Context, userID int64) error {
	return c.cartRepository.DeleteItemsByUserID(ctx, userID)
}

func (c *cartService) CheckoutCart(ctx context.Context, userID int64) (orderID int64, err error) {
	items, err := c.cartRepository.GetItemsByUserID(ctx, userID)
	if err != nil {
		return 0, err
	}

	if len(items) == 0 {
		return 0, nil
	}

	orderItems := make([]port.Item, len(items))

	for i, item := range items {
		orderItems[i] = port.Item{
			SKU:   item.SKU,
			Count: item.Count,
		}
	}

	orderID, err = c.lomsClient.CreateOrder(ctx, userID, orderItems)
	if err != nil {
		return 0, err
	}

	if err = c.cartRepository.DeleteItemsByUserID(ctx, userID); err != nil {
		return 0, err
	}
	return orderID, nil
}
