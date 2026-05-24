package notifications

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/entity"
)

//go:generate mockgen -source=notifications.go -destination=mocks/notifications_mocks.go -package=mocks

type (
	callbackClient interface {
		SendOrderStatus(ctx context.Context, order entity.Order) error
	}
)

type notificationService struct {
	callbackClient callbackClient
}

func NewNotificationService(callbackClient callbackClient) *notificationService {
	return &notificationService{
		callbackClient: callbackClient,
	}
}

func (n *notificationService) SendOrderStatus(ctx context.Context, order entity.Order) error {
	return n.callbackClient.SendOrderStatus(ctx, order)
}
