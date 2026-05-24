package entity

import (
	"errors"
	"time"
)

var (
	ErrOrderNotFound     = errors.New("order not found")
	ErrInsufficientStock = errors.New("insufficient stock")
	ErrInvalidStatus     = errors.New("invalid order status for operation")
)

type OrderStatus int

const (
	OrderStatusUnspecified OrderStatus = iota
	OrderStatusNew
	OrderStatusAwaitingPayment
	OrderStatusFailed
	OrderStatusPaid
	OrderStatusCancelled
)

type OrderItem struct {
	SKU   uint32
	Count uint32
}

type Order struct {
	ID        int64
	UserID    int64
	Items     []OrderItem
	Status    OrderStatus
	CreatedAt time.Time
	UpdatedAt time.Time
}
