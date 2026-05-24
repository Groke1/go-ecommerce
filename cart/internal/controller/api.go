package controller

import (
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/controller/cart"
	cartpb "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/cart/api/cart/v1"
	"google.golang.org/grpc"
)

type API struct {
	cartServer cartpb.CartServer
}

func New(itemService cart.ItemService, cartService cart.CartsService) *API {
	return &API{
		cartServer: cart.NewCartServer(itemService, cartService),
	}
}

func (a *API) RegisterGRPC(s *grpc.Server) {
	cartpb.RegisterCartServer(s, a.cartServer)
}
