package stocks

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	sqlcstocks "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/stocks/sqlc"
	transactor "github.com/igoroutine-courses/microservices.ecommerce.pkg/db"
	"github.com/jackc/pgx/v5"
)

type postgresRepository struct {
	queries *sqlcstocks.Queries
}

type DB interface {
	Begin(ctx context.Context) (pgx.Tx, error)
	sqlcstocks.DBTX
}

func NewPostgresRepository(qdb DB) *postgresRepository {
	return &postgresRepository{
		queries: sqlcstocks.New(qdb),
	}
}

func (r *postgresRepository) getQueries(ctx context.Context) *sqlcstocks.Queries {
	if tx, err := transactor.ExtractTx(ctx); err == nil {
		return sqlcstocks.New(tx)
	}

	return r.queries
}

func (r *postgresRepository) ReserveStock(ctx context.Context, sku, count uint32) error {
	affected, err := r.getQueries(ctx).DecrementAvailableStock(ctx, sqlcstocks.DecrementAvailableStockParams{
		Sku:   int32(sku),
		Count: int32(count),
	})

	if err != nil {
		return err
	}

	if affected == 0 {
		return entity.ErrInsufficientStock
	}

	return nil
}

func (r *postgresRepository) ReleaseStock(ctx context.Context, sku, count uint32) error {
	return r.getQueries(ctx).AddToAvailableStock(ctx, sqlcstocks.AddToAvailableStockParams{
		Sku:   int32(sku),
		Count: int32(count),
	})
}

func (r *postgresRepository) SetStock(ctx context.Context, sku uint32, count uint64) error {
	return r.getQueries(ctx).UpsertAvailableStock(ctx, sqlcstocks.UpsertAvailableStockParams{
		Sku:   int32(sku),
		Count: int32(count),
	})
}

func (r *postgresRepository) GetStock(ctx context.Context, sku uint32) (uint64, error) {
	amount, err := r.getQueries(ctx).GetAvailableStockAmount(ctx, int32(sku))

	if err != nil {
		return 0, err
	}

	return uint64(amount), nil
}
