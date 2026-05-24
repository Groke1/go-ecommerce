package controller

import (
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/controller/notifications"
	notificationspb "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/notifications/api/v1"
	"google.golang.org/grpc"
)

type API struct {
	ntfService notificationspb.NotificationsServer
}

func New(service notifications.NotificationService) *API {
	return &API{
		ntfService: notifications.NewNotificationsServer(service),
	}
}

func (a *API) RegisterGRPC(s *grpc.Server) {
	notificationspb.RegisterNotificationsServer(s, a.ntfService)
}
