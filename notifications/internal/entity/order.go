package entity

type Order struct {
	OrderID int64
	UserID  int64
	Status  OrderStatus
}

type OrderStatus int

const (
	OrderStatusUnspecified OrderStatus = iota
	OrderStatusNew
	OrderStatusAwaitingPayment
	OrderStatusFailed
	OrderStatusPaid
	OrderStatusCancelled
)
