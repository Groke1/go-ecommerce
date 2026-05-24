package notifications

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/controller/converter"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/entity"
	notifications "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/notifications/api/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

//go:generate mockgen -source=notifications.go -destination=mocks/notifications_mocks.go -package=mocks

type (
	NotificationService interface {
		SendOrderStatus(ctx context.Context, order entity.Order) error
	}
)

type notificationsServer struct {
	ntfService NotificationService
}

var _ notifications.NotificationsServer = (*notificationsServer)(nil)

func NewNotificationsServer(ntfService NotificationService) *notificationsServer {
	return &notificationsServer{
		ntfService: ntfService,
	}
}

func (n *notificationsServer) SendOrderStatusChangedNotification(
	ctx context.Context,
	req *notifications.OrderStatusChangedNotificationRequest,
) (*emptypb.Empty, error) {
	if err := req.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "%v", err)
	}

	err := n.ntfService.SendOrderStatus(ctx, entity.Order{
		OrderID: req.GetOrderId(),
		UserID:  req.GetUserId(),
		Status:  converter.ToOrderStatus(req.GetStatus()),
	})

	if err != nil {
		return &emptypb.Empty{}, status.Errorf(codes.Internal, "%v", err)
	}

	return &emptypb.Empty{}, nil
}
