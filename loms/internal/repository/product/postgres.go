package product

import (
	"context"
	"errors"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	sqlcprod "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/product/sqlc"
	"github.com/jackc/pgx/v5"
)

type postgresRepository struct {
	queries *sqlcprod.Queries
}

func NewPostgresRepository(qdb sqlcprod.DBTX) *postgresRepository {
	return &postgresRepository{
		queries: sqlcprod.New(qdb),
	}
}

func (r *postgresRepository) AddProduct(ctx context.Context, product entity.Product) (sku uint32, err error) {
	prodRow, err := r.queries.AddProduct(ctx, sqlcprod.AddProductParams{
		Name:  product.Name,
		Price: int32(product.Price),
	})

	if err != nil {
		return 0, err
	}

	return uint32(prodRow), nil
}

func (r *postgresRepository) GetProduct(ctx context.Context, sku uint32) (product entity.Product, err error) {
	prodRow, err := r.queries.GetProduct(ctx, int32(sku))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.Product{}, entity.ErrProductNotFound
		}
		return entity.Product{}, err
	}

	return entity.Product{
		Name:  prodRow.Name,
		Price: uint32(prodRow.Price),
	}, nil
}
