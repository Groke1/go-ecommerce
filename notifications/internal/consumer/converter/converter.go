package converter

import (
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/entity"
)

func ToOrderStatus(orderStatus string) entity.OrderStatus {
	switch orderStatus {
	case "new":
		return entity.OrderStatusNew
	case "awaiting_payment":
		return entity.OrderStatusAwaitingPayment
	case "failed":
		return entity.OrderStatusFailed
	case "paid":
		return entity.OrderStatusPaid
	case "cancelled":
		return entity.OrderStatusCancelled
	default:
		return entity.OrderStatusUnspecified
	}
}
