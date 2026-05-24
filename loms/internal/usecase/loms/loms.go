package loms

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	notifications "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/adapter/notifications/converter"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/port"
	repository "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/outbox"
)

//go:generate mockgen -source=loms.go -destination=mocks/loms_mocks.go -package=mocks

type (
	orderRepository interface {
		CreateOrder(ctx context.Context, order *entity.Order) (int64, error)
		GetOrder(ctx context.Context, orderID int64) (*entity.Order, error)
		GetOrderForUpdate(ctx context.Context, orderID int64) (*entity.Order, error)
		SetOrderStatus(ctx context.Context, orderID int64, status entity.OrderStatus) error
	}

	stocksRepository interface {
		ReserveStock(ctx context.Context, sku uint32, count uint32) error
		ReleaseStock(ctx context.Context, sku uint32, count uint32) error
	}

	transactor interface {
		WithTx(ctx context.Context, fn func(ctx context.Context) error) error
	}

	notificationClient interface {
		SendOrderStatusChangedNotification(
			ctx context.Context,
			userID,
			orderID int64,
			status port.OrderStatus,
		) error
	}

	outboxRepository interface {
		SendMessage(ctx context.Context, idempotencyKey string, kind repository.Kind, message []byte) error
	}
)

func NewLomsService(
	orderRepository orderRepository,
	stocksRepository stocksRepository,
	transactor transactor,
	notificationClient notificationClient,
	outboxRepository outboxRepository,
) *lomsService {
	return &lomsService{
		orderRepository:    orderRepository,
		stocksRepository:   stocksRepository,
		transactor:         transactor,
		notificationClient: notificationClient,
		outboxRepository:   outboxRepository,
	}
}

type lomsService struct {
	orderRepository    orderRepository
	stocksRepository   stocksRepository
	transactor         transactor
	notificationClient notificationClient
	outboxRepository   outboxRepository
}

func (l *lomsService) CreateOrder(ctx context.Context, userID int64, items []entity.OrderItem) (orderID int64, err error) {
	err = l.transactor.WithTx(ctx, func(ctx context.Context) error {
		for _, item := range items {
			if err = l.stocksRepository.ReserveStock(ctx, item.SKU, item.Count); err != nil {
				return fmt.Errorf("failed to reserve stocks for %d: %w", item.SKU, err)
			}
		}

		now := time.Now()
		order := &entity.Order{
			UserID:    userID,
			Items:     items,
			Status:    entity.OrderStatusAwaitingPayment,
			CreatedAt: now,
			UpdatedAt: now,
		}
		orderID, err = l.orderRepository.CreateOrder(ctx, order)
		if err != nil {
			return fmt.Errorf("failed to create order: %w", err)
		}
		order.ID = orderID
		return l.createOutboxOrderStatusChangedNotification(ctx, order)
	})
	if err != nil {
		return 0, err
	}

	return orderID, nil
}

func (l *lomsService) GetOrder(ctx context.Context, orderID int64) (order *entity.Order, err error) {
	return l.orderRepository.GetOrder(ctx, orderID)
}

func (l *lomsService) PayOrder(ctx context.Context, orderID int64) error {
	return l.transactor.WithTx(ctx, func(ctx context.Context) error {
		order, err := l.orderRepository.GetOrderForUpdate(ctx, orderID)
		if err != nil {
			return fmt.Errorf("get order error: %w", err)
		}

		if order.Status != entity.OrderStatusAwaitingPayment {
			return fmt.Errorf("order status is not awaiting payment: %w", entity.ErrInvalidStatus)
		}

		err = l.orderRepository.SetOrderStatus(ctx, orderID, entity.OrderStatusPaid)
		if err != nil {
			return fmt.Errorf("set order status error: %w", err)
		}
		order.Status = entity.OrderStatusPaid
		return l.createOutboxOrderStatusChangedNotification(ctx, order)
	})
}

func (l *lomsService) CancelOrder(ctx context.Context, orderID int64) error {
	return l.transactor.WithTx(ctx, func(ctx context.Context) error {
		order, err := l.orderRepository.GetOrderForUpdate(ctx, orderID)
		if err != nil {
			return fmt.Errorf("get order error: %w", err)
		}
		if order.Status != entity.OrderStatusAwaitingPayment {
			return fmt.Errorf("order status is not awaiting payment: %w", entity.ErrInvalidStatus)
		}

		for _, item := range order.Items {
			if err = l.stocksRepository.ReleaseStock(ctx, item.SKU, item.Count); err != nil {
				return fmt.Errorf("release stock error: %w", err)
			}
		}

		err = l.orderRepository.SetOrderStatus(ctx, orderID, entity.OrderStatusCancelled)
		if err != nil {
			return fmt.Errorf("set order status error: %w", err)
		}

		order.Status = entity.OrderStatusCancelled
		return l.createOutboxOrderStatusChangedNotification(ctx, order)
	})
}

func (l *lomsService) createOutboxOrderStatusChangedNotification(ctx context.Context, order *entity.Order) error {
	key := l.createOutboxIdempotencyKey(order.ID, order.Status)
	body := port.OrderStatusChangedNotification{
		OrderID: order.ID,
		UserID:  order.UserID,
		Status:  notifications.FromOrderStatus(order.Status),
	}
	rowBody, err := json.Marshal(body)
	if err != nil {
		return err
	}
	return l.outboxRepository.SendMessage(ctx, key, repository.KindNotification, rowBody)
}

func (l *lomsService) createOutboxIdempotencyKey(orderID int64, status entity.OrderStatus) string {
	return strconv.FormatInt(orderID, 10) + "_" + strconv.Itoa(int(status))
}

func (l *lomsService) OrderStatusChangedNotificationKindHandler(ctx context.Context, data []byte) error {
	var body port.OrderStatusChangedNotification
	err := json.Unmarshal(data, &body)
	if err != nil {
		return err
	}

	return l.notificationClient.SendOrderStatusChangedNotification(
		ctx,
		body.UserID,
		body.OrderID,
		body.Status,
	)
}
