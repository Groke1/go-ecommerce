package converter

import (
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/entity"
	notifications "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/notifications/api/v1"
)

func ToOrderStatus(orderStatus notifications.OrderStatus) entity.OrderStatus {
	switch orderStatus {
	case notifications.OrderStatus_ORDER_STATUS_UNSPECIFIED:
		return entity.OrderStatusUnspecified
	case notifications.OrderStatus_ORDER_STATUS_NEW:
		return entity.OrderStatusNew
	case notifications.OrderStatus_ORDER_STATUS_AWAITING_PAYMENT:
		return entity.OrderStatusAwaitingPayment
	case notifications.OrderStatus_ORDER_STATUS_FAILED:
		return entity.OrderStatusFailed
	case notifications.OrderStatus_ORDER_STATUS_CANCELLED:
		return entity.OrderStatusCancelled
	case notifications.OrderStatus_ORDER_STATUS_PAID:
		return entity.OrderStatusPaid
	default:
		return entity.OrderStatusUnspecified
	}
}

func FromOrderStatus(orderStatus entity.OrderStatus) notifications.OrderStatus {
	switch orderStatus {
	case entity.OrderStatusUnspecified:
		return notifications.OrderStatus_ORDER_STATUS_UNSPECIFIED
	case entity.OrderStatusNew:
		return notifications.OrderStatus_ORDER_STATUS_NEW
	case entity.OrderStatusAwaitingPayment:
		return notifications.OrderStatus_ORDER_STATUS_AWAITING_PAYMENT
	case entity.OrderStatusFailed:
		return notifications.OrderStatus_ORDER_STATUS_FAILED
	case entity.OrderStatusCancelled:
		return notifications.OrderStatus_ORDER_STATUS_CANCELLED
	case entity.OrderStatusPaid:
		return notifications.OrderStatus_ORDER_STATUS_PAID
	default:
		return notifications.OrderStatus_ORDER_STATUS_UNSPECIFIED
	}
}
