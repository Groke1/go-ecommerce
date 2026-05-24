package order

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/require"
)

var errDB = errors.New("db error")

func TestPostgresRepository_CreateOrder(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name            string
		order           *entity.Order
		setupMocks      mocksSetupFunc
		expectedOrderID int64
		expectedErr     error
	}{
		{
			name: "success",
			order: &entity.Order{
				UserID: 42,
				Status: entity.OrderStatusAwaitingPayment,
				Items: []entity.OrderItem{
					{SKU: 1001, Count: 2},
					{SKU: 1002, Count: 3},
				},
			},
			setupMocks: func(deps testDeps) {
				expectInsertOrder(deps.dbMock, 42, entity.OrderStatusAwaitingPayment, 505, nil)
				expectInsertOrderItem(deps.dbMock, 505, 1001, 2, nil)
				expectInsertOrderItem(deps.dbMock, 505, 1002, 3, nil)
			},
			expectedOrderID: 505,
			expectedErr:     nil,
		},
		{
			name: "insert order error",
			order: &entity.Order{
				UserID: 42,
				Status: entity.OrderStatusAwaitingPayment,
				Items: []entity.OrderItem{
					{SKU: 1001, Count: 2},
				},
			},
			setupMocks: func(deps testDeps) {
				expectInsertOrder(deps.dbMock, 42, entity.OrderStatusAwaitingPayment, 0, errDB)
			},
			expectedErr: errDB,
		},
		{
			name: "insert order item error",
			order: &entity.Order{
				UserID: 42,
				Status: entity.OrderStatusCancelled,
				Items: []entity.OrderItem{
					{SKU: 1001, Count: 2},
				},
			},
			setupMocks: func(deps testDeps) {
				expectInsertOrder(deps.dbMock, 42, entity.OrderStatusCancelled, 505, nil)
				expectInsertOrderItem(deps.dbMock, 505, 1001, 2, errDB)
			},
			expectedErr: errDB,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			orderID, err := deps.repo.CreateOrder(context.Background(), tc.order)

			checkError(t, err, tc.expectedErr)

			if tc.expectedErr != nil {
				require.Zero(t, orderID)
				return
			}

			require.Equal(t, tc.expectedOrderID, orderID)
		})
	}
}

func testGetOrder(t *testing.T,
	getOrder func(repo *postgresRepository, ctx context.Context, orderID int64) (*entity.Order, error)) {
	t.Parallel()
	now := time.Now()

	testCases := []struct {
		name          string
		orderID       int64
		setupMocks    mocksSetupFunc
		expectedOrder *entity.Order
		expectedErr   error
	}{
		{
			name:    "success",
			orderID: 505,
			setupMocks: func(deps testDeps) {
				expectGetOrderByID(deps.dbMock, 505, orderRow{
					id:        505,
					userID:    42,
					status:    entity.OrderStatusAwaitingPayment,
					createdAt: now,
					updatedAt: now,
				}, nil)

				expectListOrderItemsByOrderID(deps.dbMock, 505, []entity.OrderItem{
					{SKU: 1001, Count: 2},
					{SKU: 1002, Count: 3},
				}, nil)
			},
			expectedOrder: &entity.Order{
				ID:     505,
				UserID: 42,
				Status: entity.OrderStatusAwaitingPayment,
				Items: []entity.OrderItem{
					{SKU: 1001, Count: 2},
					{SKU: 1002, Count: 3},
				},
				CreatedAt: now,
				UpdatedAt: now,
			},
			expectedErr: nil,
		},
		{
			name:    "order not found",
			orderID: 505,
			setupMocks: func(deps testDeps) {
				expectGetOrderByID(deps.dbMock, 505, orderRow{}, pgx.ErrNoRows)
			},
			expectedErr: entity.ErrOrderNotFound,
		},
		{
			name:    "get order db error",
			orderID: 505,
			setupMocks: func(deps testDeps) {
				expectGetOrderByID(deps.dbMock, 505, orderRow{}, errDB)
			},
			expectedErr: errDB,
		},
		{
			name:    "list order items error",
			orderID: 505,
			setupMocks: func(deps testDeps) {
				expectGetOrderByID(deps.dbMock, 505, orderRow{
					id:        505,
					userID:    42,
					status:    entity.OrderStatusAwaitingPayment,
					createdAt: now,
					updatedAt: now,
				}, nil)

				expectListOrderItemsByOrderID(deps.dbMock, 505, nil, errDB)
			},
			expectedErr: errDB,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			order, err := getOrder(deps.repo, context.Background(), tc.orderID)

			checkError(t, err, tc.expectedErr)
			require.Equal(t, tc.expectedOrder, order)
		})
	}
}

func TestPostgresRepository_GetOrder(t *testing.T) {
	testGetOrder(t, func(repo *postgresRepository, ctx context.Context, orderID int64) (*entity.Order, error) {
		return repo.GetOrder(ctx, orderID)
	})
}

func TestPostgresRepository_GetOrderForUpdate(t *testing.T) {
	testGetOrder(t, func(repo *postgresRepository, ctx context.Context, orderID int64) (*entity.Order, error) {
		return repo.GetOrderForUpdate(ctx, orderID)
	})
}

func TestPostgresRepository_SetOrderStatus(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		orderID     int64
		status      entity.OrderStatus
		setupMocks  mocksSetupFunc
		expectedErr error
	}{
		{
			name:    "success",
			orderID: 505,
			status:  entity.OrderStatusPaid,
			setupMocks: func(deps testDeps) {
				expectSetOrderStatus(deps.dbMock, 505, entity.OrderStatusPaid, nil)
			},
			expectedErr: nil,
		},
		{
			name:    "db error",
			orderID: 505,
			status:  entity.OrderStatusPaid,
			setupMocks: func(deps testDeps) {
				expectSetOrderStatus(deps.dbMock, 505, entity.OrderStatusPaid, errDB)
			},
			expectedErr: errDB,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			err := deps.repo.SetOrderStatus(context.Background(), tc.orderID, tc.status)

			checkError(t, err, tc.expectedErr)
		})
	}
}

type mocksSetupFunc func(deps testDeps)

type testDeps struct {
	dbMock pgxmock.PgxPoolIface
	repo   *postgresRepository
}

type orderRow struct {
	id        int64
	userID    int64
	status    entity.OrderStatus
	createdAt time.Time
	updatedAt time.Time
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

func expectInsertOrder(
	dbMock pgxmock.PgxPoolIface,
	userID int64,
	status entity.OrderStatus,
	orderID int64,
	err error,
) {
	query := dbMock.ExpectQuery(".*").
		WithArgs(userID, toSQLCStatus(status))

	if err != nil {
		query.WillReturnError(err)
		return
	}
	t := time.Now()
	rows := pgxmock.NewRows([]string{"id", "user_id", "status", "created_at", "updated_at"}).
		AddRow(orderID, userID, toSQLCStatus(status), pgTimestamptz(t), pgTimestamptz(t))

	query.WillReturnRows(rows)
}

func expectInsertOrderItem(
	dbMock pgxmock.PgxPoolIface,
	orderID int64,
	sku uint32,
	count uint32,
	err error,
) {
	expectExec(dbMock, err).
		WithArgs(orderID, int32(sku), int32(count))
}

func expectGetOrderByID(
	dbMock pgxmock.PgxPoolIface,
	orderID int64,
	row orderRow,
	err error,
) {
	query := dbMock.ExpectQuery(".*").
		WithArgs(orderID)

	if err != nil {
		query.WillReturnError(err)
		return
	}

	rows := pgxmock.NewRows([]string{"id", "user_id", "status", "created_at", "updated_at"}).AddRow(row.id, row.userID, toSQLCStatus(row.status),
		pgTimestamptz(row.createdAt), pgTimestamptz(row.updatedAt),
	)

	query.WillReturnRows(rows)
}

func expectListOrderItemsByOrderID(
	dbMock pgxmock.PgxPoolIface,
	orderID int64,
	items []entity.OrderItem,
	err error,
) {
	query := dbMock.ExpectQuery(".*").
		WithArgs(orderID)

	if err != nil {
		query.WillReturnError(err)
		return
	}

	rows := pgxmock.NewRows([]string{"sku", "amount"})
	for _, item := range items {
		rows.AddRow(int32(item.SKU), int32(item.Count))
	}

	query.WillReturnRows(rows)
}

func expectSetOrderStatus(
	dbMock pgxmock.PgxPoolIface,
	orderID int64,
	status entity.OrderStatus,
	err error,
) {
	expectExec(dbMock, err).
		WithArgs(toSQLCStatus(status), pgxmock.AnyArg(), orderID)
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
