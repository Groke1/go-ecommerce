package cart

import (
	cartpb "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/cart/api/cart/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (c *cartServer) ListCart(req *cartpb.ListCartRequest, server cartpb.Cart_ListCartServer) error {
	if err := req.Validate(); err != nil {
		return status.Errorf(codes.InvalidArgument, "%v", err)
	}
	items, totalPrice, err := c.cartService.ListCart(server.Context(), req.GetUserId())
	if err != nil {
		return c.handleError(err)
	}
	if len(items) == 0 {
		return nil
	}

	respItems := make([]*cartpb.Item, len(items))
	for i, item := range items {
		respItems[i] = &cartpb.Item{
			Sku:   item.SKU,
			Count: item.Count,
			Name:  item.Name,
			Price: item.Price,
		}
	}
	return server.Send(&cartpb.ListCartResponse{
		Items:      respItems,
		TotalPrice: totalPrice,
	})
}
