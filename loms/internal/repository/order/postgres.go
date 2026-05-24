package order

import (
	"context"
	"errors"
	"time"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	sqlcorder "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/order/sqlc"
	transactor "github.com/igoroutine-courses/microservices.ecommerce.pkg/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type (
	DB interface {
		Begin(ctx context.Context) (pgx.Tx, error)
		sqlcorder.DBTX
	}
)

type postgresRepository struct {
	queries *sqlcorder.Queries
}

func NewPostgresRepository(db DB) *postgresRepository {
	return &postgresRepository{
		queries: sqlcorder.New(db),
	}
}

func (r *postgresRepository) getQueries(ctx context.Context) *sqlcorder.Queries {
	if tx, err := transactor.ExtractTx(ctx); err == nil {
		return sqlcorder.New(tx)
	}

	return r.queries
}

func (r *postgresRepository) CreateOrder(
	ctx context.Context,
	order *entity.Order,
) (int64, error) {
	queries := r.getQueries(ctx)
	orderRow, err := queries.InsertOrder(ctx, sqlcorder.InsertOrderParams{
		UserID: order.UserID,
		Status: toSQLCStatus(order.Status),
	})

	if err != nil {
		return 0, err
	}

	for _, item := range order.Items {
		err = queries.InsertOrderItem(ctx, sqlcorder.InsertOrderItemParams{
			OrderID: orderRow.ID,
			Sku:     int32(item.SKU),
			Count:   int32(item.Count),
		})

		if err != nil {
			return 0, err
		}
	}

	return orderRow.ID, nil
}

func (r *postgresRepository) getOrder(
	ctx context.Context,
	orderID int64,
	getOrderRow func(ctx context.Context, orderID int64) (sqlcorder.LomsOrder, error),
) (*entity.Order, error) {
	queries := r.getQueries(ctx)

	orderRow, err := getOrderRow(ctx, orderID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, entity.ErrOrderNotFound
		}
		return nil, err
	}

	itemRows, err := queries.ListOrderItemsByOrderID(ctx, orderID)
	if err != nil {
		return nil, err
	}

	items := make([]entity.OrderItem, len(itemRows))
	for i, item := range itemRows {
		items[i] = entity.OrderItem{
			SKU:   uint32(item.Sku),
			Count: uint32(item.Amount),
		}
	}

	return &entity.Order{
		ID:        orderRow.ID,
		UserID:    orderRow.UserID,
		Status:    toEntityStatus(orderRow.Status),
		Items:     items,
		CreatedAt: orderRow.CreatedAt.Time,
		UpdatedAt: orderRow.UpdatedAt.Time,
	}, nil
}

func (r *postgresRepository) GetOrder(ctx context.Context, orderID int64) (*entity.Order, error) {
	return r.getOrder(ctx, orderID, func(ctx context.Context, orderID int64) (sqlcorder.LomsOrder, error) {
		return r.getQueries(ctx).GetOrderByID(ctx, orderID)
	})
}

func (r *postgresRepository) GetOrderForUpdate(ctx context.Context, orderID int64) (*entity.Order, error) {
	return r.getOrder(ctx, orderID, func(ctx context.Context, orderID int64) (sqlcorder.LomsOrder, error) {
		return r.getQueries(ctx).GetOrderForUpdateByID(ctx, orderID)
	})
}

func (r *postgresRepository) SetOrderStatus(
	ctx context.Context,
	orderID int64,
	status entity.OrderStatus,
) error {
	return r.getQueries(ctx).SetOrderStatus(ctx, sqlcorder.SetOrderStatusParams{
		OrderID:   orderID,
		Status:    toSQLCStatus(status),
		UpdatedAt: pgTimestamptz(time.Now()),
	})
}

func pgTimestamptz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{
		Time:  t,
		Valid: true,
	}
}

func toSQLCStatus(status entity.OrderStatus) sqlcorder.LomsOrderStatus {
	switch status {
	case entity.OrderStatusNew:
		return sqlcorder.LomsOrderStatusNew
	case entity.OrderStatusAwaitingPayment:
		return sqlcorder.LomsOrderStatusAwaitingPayment
	case entity.OrderStatusFailed:
		return sqlcorder.LomsOrderStatusFailed
	case entity.OrderStatusPaid:
		return sqlcorder.LomsOrderStatusPaid
	case entity.OrderStatusCancelled:
		return sqlcorder.LomsOrderStatusCancelled
	default:
		return sqlcorder.LomsOrderStatusNew
	}
}

func toEntityStatus(status sqlcorder.LomsOrderStatus) entity.OrderStatus {
	switch status {
	case sqlcorder.LomsOrderStatusNew:
		return entity.OrderStatusNew
	case sqlcorder.LomsOrderStatusAwaitingPayment:
		return entity.OrderStatusAwaitingPayment
	case sqlcorder.LomsOrderStatusFailed:
		return entity.OrderStatusFailed
	case sqlcorder.LomsOrderStatusPaid:
		return entity.OrderStatusPaid
	case sqlcorder.LomsOrderStatusCancelled:
		return entity.OrderStatusCancelled
	default:
		return entity.OrderStatusNew
	}
}
