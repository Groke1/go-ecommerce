package cart

import (
	"context"
	"errors"
	"testing"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/require"
)

var errDB = errors.New("db error")

func TestPostgresRepository_AddItem(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		userID      int64
		sku         uint32
		count       uint32
		setupMocks  mocksSetupFunc
		expectedErr error
	}{
		{
			name:   "success",
			userID: 42,
			sku:    1001,
			count:  10,
			setupMocks: func(deps testDeps) {
				expectAddItem(deps.dbMock, 42, 1001, 10, nil)
			},
			expectedErr: nil,
		},
		{
			name:   "db error",
			userID: 42,
			sku:    1001,
			count:  10,
			setupMocks: func(deps testDeps) {
				expectAddItem(deps.dbMock, 42, 1001, 10, errDB)
			},
			expectedErr: errDB,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			err := deps.repo.AddItem(context.Background(), tc.userID, tc.sku, tc.count)

			checkError(t, err, tc.expectedErr)
		})
	}
}

func TestPostgresRepository_DeleteItem(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		userID      int64
		sku         uint32
		setupMocks  mocksSetupFunc
		expectedErr error
	}{
		{
			name:   "success",
			userID: 42,
			sku:    1001,
			setupMocks: func(deps testDeps) {
				expectDeleteItem(deps.dbMock, 42, 1001, nil)
			},
			expectedErr: nil,
		},
		{
			name:   "db error",
			userID: 42,
			sku:    1001,
			setupMocks: func(deps testDeps) {
				expectDeleteItem(deps.dbMock, 42, 1001, errDB)
			},
			expectedErr: errDB,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			err := deps.repo.DeleteItem(context.Background(), tc.userID, tc.sku)

			checkError(t, err, tc.expectedErr)
		})
	}
}

func TestPostgresRepository_DeleteItemsByUserID(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		userID      int64
		setupMocks  mocksSetupFunc
		expectedErr error
	}{
		{
			name:   "success",
			userID: 42,
			setupMocks: func(deps testDeps) {
				expectClearCart(deps.dbMock, 42, nil)
			},
			expectedErr: nil,
		},
		{
			name:   "db error",
			userID: 42,
			setupMocks: func(deps testDeps) {
				expectClearCart(deps.dbMock, 42, errDB)
			},
			expectedErr: errDB,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			err := deps.repo.DeleteItemsByUserID(context.Background(), tc.userID)

			checkError(t, err, tc.expectedErr)
		})
	}
}

func TestPostgresRepository_GetItemsByUserID(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		userID        int64
		setupMocks    mocksSetupFunc
		expectedItems []entity.OrderItem
		expectedErr   error
	}{
		{
			name:   "success",
			userID: 42,
			setupMocks: func(deps testDeps) {
				expectGetCart(deps.dbMock, 42, []entity.OrderItem{
					{SKU: 1001, Count: 2},
					{SKU: 1002, Count: 3},
				}, nil)
			},
			expectedItems: []entity.OrderItem{
				{SKU: 1001, Count: 2},
				{SKU: 1002, Count: 3},
			},
			expectedErr: nil,
		},
		{
			name:   "db error",
			userID: 42,
			setupMocks: func(deps testDeps) {
				expectGetCart(deps.dbMock, 42, nil, errDB)
			},
			expectedItems: nil,
			expectedErr:   errDB,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			items, err := deps.repo.GetItemsByUserID(context.Background(), tc.userID)

			checkError(t, err, tc.expectedErr)

			require.Equal(t, tc.expectedItems, items)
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

func expectAddItem(
	dbMock pgxmock.PgxConnIface,
	userID int64,
	sku uint32,
	count uint32,
	err error,
) {
	expectExec(dbMock, err).
		WithArgs(userID, int32(sku), int32(count))
}

func expectDeleteItem(
	dbMock pgxmock.PgxConnIface,
	userID int64,
	sku uint32,
	err error,
) {
	expectExec(dbMock, err).
		WithArgs(userID, int32(sku))
}

func expectClearCart(
	dbMock pgxmock.PgxConnIface,
	userID int64,
	err error,
) {
	expectExec(dbMock, err).
		WithArgs(userID)
}

func expectGetCart(
	dbMock pgxmock.PgxConnIface,
	userID int64,
	items []entity.OrderItem,
	err error,
) {
	query := dbMock.ExpectQuery(".*").
		WithArgs(userID)

	if err != nil {
		query.WillReturnError(err)
		return
	}

	rows := pgxmock.NewRows([]string{"sku", "count"})
	for _, item := range items {
		rows.AddRow(int32(item.SKU), int32(item.Count))
	}

	query.WillReturnRows(rows)
}

func expectExec(
	dbMock pgxmock.PgxConnIface,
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
