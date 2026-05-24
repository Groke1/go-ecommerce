package product

import (
	"context"
	"errors"
	"testing"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/require"
)

var errDB = errors.New("db error")

func TestPostgresRepository_AddProduct(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		product     entity.Product
		setupMocks  mocksSetupFunc
		expectedSKU uint32
		expectedErr error
	}{
		{
			name: "success",
			product: entity.Product{
				Name:  "Product 1",
				Price: 250,
			},
			setupMocks: func(deps testDeps) {
				expectAddProduct(deps.dbMock, "Product 1", 250, 50, nil)
			},
			expectedSKU: 50,
			expectedErr: nil,
		},
		{
			name: "db error",
			product: entity.Product{
				Name:  "Product 2",
				Price: 500,
			},
			setupMocks: func(deps testDeps) {
				expectAddProduct(deps.dbMock, "Product 2", 500, 100, errDB)
			},
			expectedErr: errDB,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			sku, err := deps.repo.AddProduct(context.Background(), tc.product)

			checkError(t, err, tc.expectedErr)

			require.Equal(t, tc.expectedSKU, sku)
		})
	}
}

func TestPostgresRepository_GetProduct(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name            string
		sku             uint32
		setupMocks      mocksSetupFunc
		expectedProduct entity.Product
		expectedErr     error
	}{
		{
			name: "success",
			sku:  50,
			setupMocks: func(deps testDeps) {
				expectGetProduct(deps.dbMock, 50, "Product 1", 250, false, nil)
			},
			expectedProduct: entity.Product{
				Name:  "Product 1",
				Price: 250,
			},
			expectedErr: nil,
		},
		{
			name: "db error",
			sku:  24,
			setupMocks: func(deps testDeps) {
				expectGetProduct(deps.dbMock, 24, "Product 2", 500, false, errDB)
			},
			expectedErr: errDB,
		},
		{
			name: "product not found",
			sku:  12,
			setupMocks: func(deps testDeps) {
				expectGetProduct(deps.dbMock, 12, "Product 3", 1500, true, nil)
			},
			expectedErr: entity.ErrProductNotFound,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			prod, err := deps.repo.GetProduct(context.Background(), tc.sku)

			checkError(t, err, tc.expectedErr)

			require.Equal(t, tc.expectedProduct, prod)
		})
	}
}

type mocksSetupFunc func(deps testDeps)

type testDeps struct {
	dbMock pgxmock.PgxConnIface
	repo   *postgresRepository
}

func newTestDeps(t *testing.T) testDeps {
	t.Helper()

	dbMock, err := pgxmock.NewConn()
	require.NoError(t, err)

	t.Cleanup(func() {
		require.NoError(t, dbMock.ExpectationsWereMet())
		dbMock.Close(context.Background())
	})

	return testDeps{
		dbMock: dbMock,
		repo:   NewPostgresRepository(dbMock),
	}
}

func expectAddProduct(
	dbMock pgxmock.PgxConnIface,
	name string,
	price uint32,
	sku uint32,
	err error,
) {
	query := dbMock.ExpectQuery(".*").WithArgs(name, int32(price))
	if err != nil {
		query.WillReturnError(err)
		return
	}
	query.WillReturnRows(pgxmock.NewRows([]string{"sku"}).AddRow(sku))
}

func expectGetProduct(
	dbMock pgxmock.PgxConnIface,
	sku uint32,
	name string,
	price uint32,
	isNoRows bool,
	err error,
) {
	query := dbMock.ExpectQuery(".*").WithArgs(int32(sku))
	if err != nil {
		query.WillReturnError(err)
		return
	}

	if isNoRows {
		query.WillReturnRows(pgxmock.NewRows([]string{"name", "price"}))
		return
	}
	query.WillReturnRows(pgxmock.NewRows([]string{"name", "price"}).AddRow(name, price))

}

func checkError(t *testing.T, actualErr error, expectedErr error) {
	t.Helper()

	if expectedErr == nil {
		require.NoError(t, actualErr)
		return
	}

	require.Error(t, actualErr)
	require.True(t, errors.Is(actualErr, expectedErr))
}
