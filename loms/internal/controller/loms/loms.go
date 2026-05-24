package loms

import (
	"context"
	"errors"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/controller/converter"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	lomspb "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/loms/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

//go:generate mockgen -source=loms.go -destination=mocks/loms_mocks.go -package=mocks

type (
	Service interface {
		CreateOrder(ctx context.Context, userID int64, items []entity.OrderItem) (orderID int64, err error)
		GetOrder(ctx context.Context, orderID int64) (order *entity.Order, err error)
		PayOrder(ctx context.Context, orderID int64) error
		CancelOrder(ctx context.Context, orderID int64) error
	}
)

var _ lomspb.LomsServer = (*lomsServer)(nil)

type lomsServer struct {
	lomsService Service
}

func NewLomsServer(lomsService Service) *lomsServer {
	return &lomsServer{
		lomsService: lomsService,
	}
}

func (l *lomsServer) CreateOrder(ctx context.Context, req *lomspb.CreateOrderRequest) (*lomspb.CreateOrderResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	items := req.GetItems()
	orderItems := make([]entity.OrderItem, len(items))
	for i, item := range items {
		orderItems[i] = entity.OrderItem{
			SKU:   item.GetSku(),
			Count: item.GetCount(),
		}
	}
	orderID, err := l.lomsService.CreateOrder(ctx, req.GetUserId(), orderItems)
	if err != nil {
		return nil, l.handleError(err)
	}

	return &lomspb.CreateOrderResponse{
		OrderId: orderID,
	}, nil
}

func (l *lomsServer) GetOrder(ctx context.Context, req *lomspb.GetOrderRequest) (*lomspb.GetOrderResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "%v", err)
	}
	order, err := l.lomsService.GetOrder(ctx, req.GetOrderId())

	if err != nil {
		return nil, l.handleError(err)
	}

	items := make([]*lomspb.Item, len(order.Items))
	for i, item := range order.Items {
		items[i] = &lomspb.Item{
			Sku:   item.SKU,
			Count: item.Count,
		}
	}

	return &lomspb.GetOrderResponse{
		Status:    converter.FromOrderStatus(order.Status),
		UserId:    order.UserID,
		Items:     items,
		CreatedAt: timestamppb.New(order.CreatedAt),
		UpdatedAt: timestamppb.New(order.UpdatedAt),
	}, nil
}

func (l *lomsServer) PayOrder(ctx context.Context, req *lomspb.PayOrderRequest) (*emptypb.Empty, error) {
	if err := req.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "%v", err)
	}
	if err := l.lomsService.PayOrder(ctx, req.GetOrderId()); err != nil {
		return nil, l.handleError(err)
	}
	return &emptypb.Empty{}, nil
}

func (l *lomsServer) CancelOrder(ctx context.Context, req *lomspb.CancelOrderRequest) (*emptypb.Empty, error) {
	if err := req.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "%v", err)
	}
	if err := l.lomsService.CancelOrder(ctx, req.GetOrderId()); err != nil {
		return nil, l.handleError(err)
	}
	return &emptypb.Empty{}, nil
}

func (l *lomsServer) handleError(err error) error {
	switch {
	case errors.Is(err, entity.ErrOrderNotFound):
		return status.Errorf(codes.NotFound, "order not found")
	case errors.Is(err, entity.ErrInvalidStatus):
		return status.Errorf(codes.FailedPrecondition, "invalid order status")
	case errors.Is(err, entity.ErrInsufficientStock):
		return status.Errorf(codes.FailedPrecondition, "insufficient stock")
	default:
		return status.Errorf(codes.Internal, "%v", err)
	}
}
