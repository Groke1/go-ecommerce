package stocks

import (
	"context"
	"errors"
	"testing"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/require"
)

var errDB = errors.New("db error")

func TestPostgresRepository_ReserveStock(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		sku         uint32
		count       uint32
		setupMocks  mocksSetupFunc
		expectedErr error
	}{
		{
			name:  "success",
			sku:   1001,
			count: 2,
			setupMocks: func(deps testDeps) {
				expectDecrementAvailableStock(deps.dbMock, 1001, 2, "1", nil)
			},
			expectedErr: nil,
		},
		{
			name:  "db error",
			sku:   1002,
			count: 3,
			setupMocks: func(deps testDeps) {
				expectDecrementAvailableStock(deps.dbMock, 1002, 3, "1", errDB)
			},
			expectedErr: errDB,
		},
		{
			name:  "insufficient stock",
			sku:   1003,
			count: 4,
			setupMocks: func(deps testDeps) {
				expectDecrementAvailableStock(deps.dbMock, 1003, 4, "0", nil)
			},
			expectedErr: entity.ErrInsufficientStock,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			err := deps.repo.ReserveStock(context.Background(), tc.sku, tc.count)

			checkError(t, err, tc.expectedErr)
		})
	}
}

func TestPostgresRepository_ReleaseStock(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		sku         uint32
		count       uint32
		setupMocks  mocksSetupFunc
		expectedErr error
	}{
		{
			name:  "success",
			sku:   1001,
			count: 2,
			setupMocks: func(deps testDeps) {
				expectAddToAvailableStock(deps.dbMock, 1001, 2, nil)
			},
			expectedErr: nil,
		},
		{
			name:  "db error",
			sku:   1002,
			count: 3,
			setupMocks: func(deps testDeps) {
				expectAddToAvailableStock(deps.dbMock, 1002, 3, errDB)
			},
			expectedErr: errDB,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			err := deps.repo.ReleaseStock(context.Background(), tc.sku, tc.count)

			checkError(t, err, tc.expectedErr)
		})
	}
}

func TestPostgresRepository_SetStock(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		sku         uint32
		count       uint64
		setupMocks  mocksSetupFunc
		expectedErr error
	}{
		{
			name:  "success",
			sku:   1001,
			count: 2,
			setupMocks: func(deps testDeps) {
				expectUpsertAvailableStock(deps.dbMock, 1001, 2, nil)
			},
			expectedErr: nil,
		},
		{
			name:  "db error",
			sku:   1002,
			count: 3,
			setupMocks: func(deps testDeps) {
				expectUpsertAvailableStock(deps.dbMock, 1002, 3, errDB)
			},
			expectedErr: errDB,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			err := deps.repo.SetStock(context.Background(), tc.sku, tc.count)

			checkError(t, err, tc.expectedErr)
		})
	}
}

func TestPostgresRepository_GetStock(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		sku           uint32
		setupMocks    mocksSetupFunc
		expectedCount uint64
		expectedErr   error
	}{
		{
			name: "success",
			sku:  1001,
			setupMocks: func(deps testDeps) {
				expectGetAvailableStockAmount(deps.dbMock, 1001, 2, nil)
			},
			expectedCount: 2,
			expectedErr:   nil,
		},
		{
			name: "db error",
			sku:  1002,
			setupMocks: func(deps testDeps) {
				expectGetAvailableStockAmount(deps.dbMock, 1002, 0, errDB)
			},
			expectedErr: errDB,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			count, err := deps.repo.GetStock(context.Background(), tc.sku)

			checkError(t, err, tc.expectedErr)

			require.Equal(t, tc.expectedCount, count)
		})
	}
}

type mocksSetupFunc func(deps testDeps)

type testDeps struct {
	dbMock pgxmock.PgxPoolIface
	repo   *postgresRepository
}

func newTestDeps(t *testing.T) testDeps {
	t.Helper()

	dbMock, err := pgxmock.NewPool()
	require.NoError(t, err)

	t.Cleanup(func() {
		require.NoError(t, dbMock.ExpectationsWereMet())
		dbMock.Close()
	})

	return testDeps{
		dbMock: dbMock,
		repo:   NewPostgresRepository(dbMock),
	}
}

func expectDecrementAvailableStock(
	dbMock pgxmock.PgxPoolIface,
	sku uint32,
	count uint32,
	affectedRows string,
	err error,
) {
	exec := dbMock.ExpectExec(".*").
		WithArgs(int32(count), int32(sku))

	if err != nil {
		exec.WillReturnError(err)
		return
	}

	exec.WillReturnResult(pgconn.NewCommandTag("UPDATE " + affectedRows))
}

func expectAddToAvailableStock(
	dbMock pgxmock.PgxPoolIface,
	sku uint32,
	count uint32,
	err error,
) {
	expectExec(dbMock, err).
		WithArgs(int32(sku), int32(count))
}

func expectUpsertAvailableStock(
	dbMock pgxmock.PgxPoolIface,
	sku uint32,
	count uint64,
	err error,
) {
	expectExec(dbMock, err).
		WithArgs(int32(sku), int32(count))
}

func expectGetAvailableStockAmount(
	dbMock pgxmock.PgxPoolIface,
	sku uint32,
	count uint64,
	err error,
) {
	query := dbMock.ExpectQuery(".*").
		WithArgs(int32(sku))

	if err != nil {
		query.WillReturnError(err)
		return
	}

	rows := pgxmock.NewRows([]string{"count"}).
		AddRow(int32(count))

	query.WillReturnRows(rows)
}

func expectExec(
	dbMock pgxmock.PgxPoolIface,
	err error,
) *pgxmock.ExpectedExec {
	exec := dbMock.ExpectExec(".*")

	if err != nil {
		exec.WillReturnError(err)
		return exec
	}

	exec.WillReturnResult(pgconn.NewCommandTag("INSERT 1"))
	return exec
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
