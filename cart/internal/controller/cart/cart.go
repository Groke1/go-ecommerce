package cart

import (
	"context"
	"errors"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
	cartpb "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/cart/api/cart/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

//go:generate mockgen -source=cart.go -destination=mocks/cart_mocks.go -package=mocks
//go:generate mockgen -destination=mocks/listcartserver_mocks.go -package=mocks github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/cart/api/cart/v1 Cart_ListCartServer

type (
	ItemService interface {
		AddItem(ctx context.Context, userID int64, sku, count uint32) error
		DeleteItem(ctx context.Context, userID int64, sku uint32) error
	}

	CartsService interface {
		ListCart(ctx context.Context, userID int64) (items []entity.OrderItem, totalPrice uint32, err error)
		ClearCart(ctx context.Context, userID int64) error
		CheckoutCart(ctx context.Context, userID int64) (orderID int64, err error)
	}
)

var _ cartpb.CartServer = (*cartServer)(nil)

type cartServer struct {
	itemService ItemService
	cartService CartsService
}

func NewCartServer(
	itemService ItemService,
	cartService CartsService,
) *cartServer {
	return &cartServer{
		itemService: itemService,
		cartService: cartService,
	}
}

func (c *cartServer) handleError(err error) error {
	switch {
	case errors.Is(err, entity.ErrProductNotFound):
		return status.Errorf(codes.NotFound, "product not found")
	case errors.Is(err, entity.ErrInsufficientStock):
		return status.Errorf(codes.FailedPrecondition, "insufficient stock")
	default:
		return status.Errorf(codes.Internal, "%v", err)
	}
}
