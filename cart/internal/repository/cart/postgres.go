package cart

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
	sqlccart "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/repository/cart/sqlc"
)

type postgresRepository struct {
	queries *sqlccart.Queries
}

func NewPostgresRepository(qdb sqlccart.DBTX) *postgresRepository {
	return &postgresRepository{
		queries: sqlccart.New(qdb),
	}
}

func (r *postgresRepository) AddItem(ctx context.Context, userID int64, sku, count uint32) error {
	return r.queries.AddItem(ctx, sqlccart.AddItemParams{
		UserID: userID,
		Sku:    int32(sku),
		Count:  int32(count),
	})
}

func (r *postgresRepository) DeleteItem(ctx context.Context, userID int64, sku uint32) error {
	return r.queries.DeleteItem(ctx, sqlccart.DeleteItemParams{
		UserID: userID,
		Sku:    int32(sku),
	})
}

func (r *postgresRepository) DeleteItemsByUserID(ctx context.Context, userID int64) error {
	return r.queries.ClearCart(ctx, userID)
}

func (r *postgresRepository) GetItemsByUserID(ctx context.Context, userID int64) ([]entity.OrderItem, error) {
	cartRows, err := r.queries.GetCart(ctx, userID)
	if err != nil {
		return nil, err
	}

	items := make([]entity.OrderItem, len(cartRows))
	for i, row := range cartRows {
		items[i] = entity.OrderItem{
			SKU:   uint32(row.Sku),
			Count: uint32(row.Count),
		}
	}
	return items, nil
}
