package loms

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"testing"

	"go.uber.org/mock/gomock"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/port"
	repository "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/outbox"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/usecase/loms/mocks"
	"github.com/stretchr/testify/require"
)

var errRepo = errors.New("repo error")
var errStocks = errors.New("stocks error")
var errOutbox = errors.New("outbox error")
var errNotification = errors.New("notification error")
var errTx = errors.New("tx error")

func TestLomsService_CreateOrder(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name            string
		userID          int64
		items           []entity.OrderItem
		setupMocks      mocksSetupFunc
		expectedOrderID int64
		expectedErr     error
	}{
		{
			name:   "success",
			userID: 42,
			items: []entity.OrderItem{
				{SKU: 1001, Count: 2},
				{SKU: 1002, Count: 3},
			},
			setupMocks: func(deps testDeps) {
				items := []entity.OrderItem{
					{SKU: 1001, Count: 2},
					{SKU: 1002, Count: 3},
				}

				expectWithTx(deps.transactor, nil)
				expectReserveStock(deps.stocksRepository, 1001, 2, nil)
				expectReserveStock(deps.stocksRepository, 1002, 3, nil)
				expectCreateOrder(t, deps.orderRepository, 42, items, 505, nil)
				expectSendOrderStatusChangedOutbox(
					t,
					deps.outboxRepository,
					createOutboxIdempotencyKey(505, entity.OrderStatusAwaitingPayment),
					505,
					42,
					port.OrderStatusAwaitingPayment,
					nil,
				)
			},
			expectedOrderID: 505,
			expectedErr:     nil,
		},

		{
			name:   "transaction error",
			userID: 42,
			items: []entity.OrderItem{
				{SKU: 1001, Count: 2},
			},
			setupMocks: func(deps testDeps) {
				expectWithTx(deps.transactor, errTx)
			},
			expectedOrderID: 0,
			expectedErr:     errTx,
		},

		{
			name:   "reserve stock error",
			userID: 42,
			items: []entity.OrderItem{
				{SKU: 1001, Count: 2},
			},
			setupMocks: func(deps testDeps) {
				expectWithTx(deps.transactor, nil)
				expectReserveStock(deps.stocksRepository, 1001, 2, errStocks)
			},
			expectedOrderID: 0,
			expectedErr:     errStocks,
		},
		{
			name:   "create order error",
			userID: 42,
			items: []entity.OrderItem{
				{SKU: 1001, Count: 2},
			},
			setupMocks: func(deps testDeps) {
				items := []entity.OrderItem{
					{SKU: 1001, Count: 2},
				}

				expectWithTx(deps.transactor, nil)
				expectReserveStock(deps.stocksRepository, 1001, 2, nil)
				expectCreateOrder(t, deps.orderRepository, 42, items, 0, errRepo)
			},
			expectedOrderID: 0,
			expectedErr:     errRepo,
		},
		{
			name:   "outbox error",
			userID: 42,
			items: []entity.OrderItem{
				{SKU: 1001, Count: 2},
			},
			setupMocks: func(deps testDeps) {
				items := []entity.OrderItem{
					{SKU: 1001, Count: 2},
				}

				expectWithTx(deps.transactor, nil)
				expectReserveStock(deps.stocksRepository, 1001, 2, nil)
				expectCreateOrder(t, deps.orderRepository, 42, items, 505, nil)
				expectSendOrderStatusChangedOutbox(
					t,
					deps.outboxRepository,
					createOutboxIdempotencyKey(505, entity.OrderStatusAwaitingPayment),
					505,
					42,
					port.OrderStatusAwaitingPayment,
					errOutbox,
				)
			},
			expectedOrderID: 0,
			expectedErr:     errOutbox,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			orderID, err := deps.service.CreateOrder(context.Background(), tc.userID, tc.items)

			checkError(t, err, tc.expectedErr)

			if tc.expectedErr != nil {
				require.Zero(t, orderID)
				return
			}

			require.Equal(t, tc.expectedOrderID, orderID)
		})
	}
}

func TestLomsService_GetOrder(t *testing.T) {
	t.Parallel()

	order := &entity.Order{
		ID:     505,
		UserID: 42,
		Items: []entity.OrderItem{
			{SKU: 1001, Count: 2},
		},
		Status: entity.OrderStatusAwaitingPayment,
	}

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
				expectGetOrder(deps.orderRepository, 505, order, nil)
			},
			expectedOrder: order,
			expectedErr:   nil,
		},
		{
			name:    "repository error",
			orderID: 505,
			setupMocks: func(deps testDeps) {
				expectGetOrder(deps.orderRepository, 505, nil, errRepo)
			},
			expectedErr: errRepo,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			order, err := deps.service.GetOrder(context.Background(), tc.orderID)

			checkError(t, err, tc.expectedErr)
			require.Equal(t, tc.expectedOrder, order)
		})
	}
}

func TestLomsService_PayOrder(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		orderID     int64
		setupMocks  mocksSetupFunc
		expectedErr error
	}{
		{
			name:    "success",
			orderID: 505,
			setupMocks: func(deps testDeps) {
				order := &entity.Order{
					ID:     505,
					UserID: 42,
					Status: entity.OrderStatusAwaitingPayment,
				}

				expectWithTx(deps.transactor, nil)
				expectGetOrderForUpdate(deps.orderRepository, 505, order, nil)
				expectSetOrderStatus(deps.orderRepository, 505, entity.OrderStatusPaid, nil)
				expectSendOrderStatusChangedOutbox(
					t,
					deps.outboxRepository,
					createOutboxIdempotencyKey(505, entity.OrderStatusPaid),
					505,
					42,
					port.OrderStatusPaid,
					nil,
				)
			},
			expectedErr: nil,
		},
		{
			name:    "transaction error",
			orderID: 505,
			setupMocks: func(deps testDeps) {
				expectWithTx(deps.transactor, errTx)
			},
			expectedErr: errTx,
		},
		{
			name:    "get order error",
			orderID: 505,
			setupMocks: func(deps testDeps) {
				expectWithTx(deps.transactor, nil)
				expectGetOrderForUpdate(deps.orderRepository, 505, nil, errRepo)
			},
			expectedErr: errRepo,
		},
		{
			name:    "invalid status",
			orderID: 505,
			setupMocks: func(deps testDeps) {
				order := &entity.Order{
					ID:     505,
					UserID: 42,
					Status: entity.OrderStatusPaid,
				}

				expectWithTx(deps.transactor, nil)
				expectGetOrderForUpdate(deps.orderRepository, 505, order, nil)
			},
			expectedErr: entity.ErrInvalidStatus,
		},
		{
			name:    "set order status error",
			orderID: 505,
			setupMocks: func(deps testDeps) {
				order := &entity.Order{
					ID:     505,
					UserID: 42,
					Status: entity.OrderStatusAwaitingPayment,
				}

				expectWithTx(deps.transactor, nil)
				expectGetOrderForUpdate(deps.orderRepository, 505, order, nil)
				expectSetOrderStatus(deps.orderRepository, 505, entity.OrderStatusPaid, errRepo)
			},
			expectedErr: errRepo,
		},
		{
			name:    "outbox error",
			orderID: 505,
			setupMocks: func(deps testDeps) {
				order := &entity.Order{
					ID:     505,
					UserID: 42,
					Status: entity.OrderStatusAwaitingPayment,
				}

				expectWithTx(deps.transactor, nil)
				expectGetOrderForUpdate(deps.orderRepository, 505, order, nil)
				expectSetOrderStatus(deps.orderRepository, 505, entity.OrderStatusPaid, nil)
				expectSendOrderStatusChangedOutbox(
					t,
					deps.outboxRepository,
					createOutboxIdempotencyKey(505, entity.OrderStatusPaid),
					505,
					42,
					port.OrderStatusPaid,
					errOutbox,
				)
			},
			expectedErr: errOutbox,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			err := deps.service.PayOrder(context.Background(), tc.orderID)

			checkError(t, err, tc.expectedErr)
		})
	}
}

func TestLomsService_CancelOrder(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		orderID     int64
		setupMocks  mocksSetupFunc
		expectedErr error
	}{
		{
			name:    "success",
			orderID: 505,
			setupMocks: func(deps testDeps) {
				order := &entity.Order{
					ID:     505,
					UserID: 42,
					Status: entity.OrderStatusAwaitingPayment,
					Items: []entity.OrderItem{
						{SKU: 1001, Count: 2},
						{SKU: 1002, Count: 3},
					},
				}

				expectWithTx(deps.transactor, nil)
				expectGetOrderForUpdate(deps.orderRepository, 505, order, nil)
				expectReleaseStock(deps.stocksRepository, 1001, 2, nil)
				expectReleaseStock(deps.stocksRepository, 1002, 3, nil)
				expectSetOrderStatus(deps.orderRepository, 505, entity.OrderStatusCancelled, nil)
				expectSendOrderStatusChangedOutbox(
					t,
					deps.outboxRepository,
					createOutboxIdempotencyKey(505, entity.OrderStatusCancelled),
					505,
					42,
					port.OrderStatusCancelled,
					nil,
				)
			},
			expectedErr: nil,
		},
		{
			name:    "transaction error",
			orderID: 505,
			setupMocks: func(deps testDeps) {
				expectWithTx(deps.transactor, errTx)
			},
			expectedErr: errTx,
		},
		{
			name:    "get order error",
			orderID: 505,
			setupMocks: func(deps testDeps) {
				expectWithTx(deps.transactor, nil)
				expectGetOrderForUpdate(deps.orderRepository, 505, nil, errRepo)
			},
			expectedErr: errRepo,
		},
		{
			name:    "invalid status",
			orderID: 505,
			setupMocks: func(deps testDeps) {
				order := &entity.Order{
					ID:     505,
					UserID: 42,
					Status: entity.OrderStatusPaid,
				}

				expectWithTx(deps.transactor, nil)
				expectGetOrderForUpdate(deps.orderRepository, 505, order, nil)
			},
			expectedErr: entity.ErrInvalidStatus,
		},
		{
			name:    "release stock error",
			orderID: 505,
			setupMocks: func(deps testDeps) {
				order := &entity.Order{
					ID:     505,
					UserID: 42,
					Status: entity.OrderStatusAwaitingPayment,
					Items: []entity.OrderItem{
						{SKU: 1001, Count: 2},
					},
				}

				expectWithTx(deps.transactor, nil)
				expectGetOrderForUpdate(deps.orderRepository, 505, order, nil)
				expectReleaseStock(deps.stocksRepository, 1001, 2, errStocks)
			},
			expectedErr: errStocks,
		},
		{
			name:    "set order status error",
			orderID: 505,
			setupMocks: func(deps testDeps) {
				order := &entity.Order{
					ID:     505,
					UserID: 42,
					Status: entity.OrderStatusAwaitingPayment,
					Items: []entity.OrderItem{
						{SKU: 1001, Count: 2},
					},
				}

				expectWithTx(deps.transactor, nil)
				expectGetOrderForUpdate(deps.orderRepository, 505, order, nil)
				expectReleaseStock(deps.stocksRepository, 1001, 2, nil)
				expectSetOrderStatus(deps.orderRepository, 505, entity.OrderStatusCancelled, errRepo)
			},
			expectedErr: errRepo,
		},
		{
			name:    "outbox error",
			orderID: 505,
			setupMocks: func(deps testDeps) {
				order := &entity.Order{
					ID:     505,
					UserID: 42,
					Status: entity.OrderStatusAwaitingPayment,
					Items: []entity.OrderItem{
						{SKU: 1001, Count: 2},
					},
				}

				expectWithTx(deps.transactor, nil)
				expectGetOrderForUpdate(deps.orderRepository, 505, order, nil)
				expectReleaseStock(deps.stocksRepository, 1001, 2, nil)
				expectSetOrderStatus(deps.orderRepository, 505, entity.OrderStatusCancelled, nil)
				expectSendOrderStatusChangedOutbox(
					t,
					deps.outboxRepository,
					createOutboxIdempotencyKey(505, entity.OrderStatusCancelled),
					505,
					42,
					port.OrderStatusCancelled,
					errOutbox,
				)
			},
			expectedErr: errOutbox,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			err := deps.service.CancelOrder(context.Background(), tc.orderID)

			checkError(t, err, tc.expectedErr)
		})
	}
}

func TestLomsService_OrderStatusChangedNotificationKindHandler(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		data        []byte
		setupMocks  mocksSetupFunc
		expectedErr error
	}{
		{
			name: "success",
			data: marshal(t, port.OrderStatusChangedNotification{
				UserID:  42,
				OrderID: 505,
				Status:  port.OrderStatusPaid,
			}),
			setupMocks: func(deps testDeps) {
				expectSendOrderStatusChangedNotification(
					deps.notificationClient,
					42,
					505,
					port.OrderStatusPaid,
					nil,
				)
			},
			expectedErr: nil,
		},
		{
			name: "notification error",
			data: marshal(t, port.OrderStatusChangedNotification{
				UserID:  43,
				OrderID: 506,
				Status:  port.OrderStatusPaid,
			}),
			setupMocks: func(deps testDeps) {
				expectSendOrderStatusChangedNotification(
					deps.notificationClient,
					43,
					506,
					port.OrderStatusPaid,
					errNotification,
				)
			},
			expectedErr: errNotification,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			err := deps.service.OrderStatusChangedNotificationKindHandler(context.Background(), tc.data)

			checkError(t, err, tc.expectedErr)
		})
	}
}

type mocksSetupFunc func(deps testDeps)

type testDeps struct {
	orderRepository    *mocks.MockorderRepository
	stocksRepository   *mocks.MockstocksRepository
	transactor         *mocks.Mocktransactor
	notificationClient *mocks.MocknotificationClient
	outboxRepository   *mocks.MockoutboxRepository
	service            *lomsService
}

func newTestDeps(t *testing.T) testDeps {
	t.Helper()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	orderRepository := mocks.NewMockorderRepository(ctrl)
	stocksRepository := mocks.NewMockstocksRepository(ctrl)
	transactor := mocks.NewMocktransactor(ctrl)
	notificationClient := mocks.NewMocknotificationClient(ctrl)
	outboxRepository := mocks.NewMockoutboxRepository(ctrl)

	return testDeps{
		orderRepository:    orderRepository,
		stocksRepository:   stocksRepository,
		transactor:         transactor,
		notificationClient: notificationClient,
		outboxRepository:   outboxRepository,
		service: NewLomsService(
			orderRepository,
			stocksRepository,
			transactor,
			notificationClient,
			outboxRepository,
		),
	}
}

func expectWithTx(
	transactor *mocks.Mocktransactor,
	err error,
) {
	transactor.EXPECT().
		WithTx(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, fn func(ctx context.Context) error) error {
			if err != nil {
				return err
			}

			return fn(ctx)
		}).Times(1)
}

func expectReserveStock(
	stocksRepository *mocks.MockstocksRepository,
	sku uint32,
	count uint32,
	err error,
) {
	stocksRepository.EXPECT().
		ReserveStock(gomock.Any(), sku, count).
		Return(err).Times(1)
}

func expectReleaseStock(
	stocksRepository *mocks.MockstocksRepository,
	sku uint32,
	count uint32,
	err error,
) {
	stocksRepository.EXPECT().
		ReleaseStock(gomock.Any(), sku, count).
		Return(err).Times(1)
}

func expectCreateOrder(
	t *testing.T,
	orderRepository *mocks.MockorderRepository,
	userID int64,
	items []entity.OrderItem,
	orderID int64,
	err error,
) {
	t.Helper()

	orderRepository.EXPECT().
		CreateOrder(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, order *entity.Order) (int64, error) {
			require.Equal(t, userID, order.UserID)
			require.Equal(t, items, order.Items)
			require.Equal(t, entity.OrderStatusAwaitingPayment, order.Status)
			require.False(t, order.CreatedAt.IsZero())
			require.False(t, order.UpdatedAt.IsZero())

			return orderID, err
		}).Times(1)
}

func expectGetOrder(
	orderRepository *mocks.MockorderRepository,
	orderID int64,
	order *entity.Order,
	err error,
) {
	orderRepository.EXPECT().
		GetOrder(gomock.Any(), orderID).
		Return(order, err).Times(1)
}

func expectGetOrderForUpdate(
	orderRepository *mocks.MockorderRepository,
	orderID int64,
	order *entity.Order,
	err error,
) {
	orderRepository.EXPECT().
		GetOrderForUpdate(gomock.Any(), orderID).
		Return(order, err).Times(1)
}

func expectSetOrderStatus(
	orderRepository *mocks.MockorderRepository,
	orderID int64,
	status entity.OrderStatus,
	err error,
) {
	orderRepository.EXPECT().
		SetOrderStatus(gomock.Any(), orderID, status).
		Return(err).Times(1)
}

func expectSendOrderStatusChangedOutbox(
	t *testing.T,
	outboxRepository *mocks.MockoutboxRepository,
	idempotencyKey string,
	orderID int64,
	userID int64,
	status port.OrderStatus,
	err error,
) {
	t.Helper()

	outboxRepository.EXPECT().
		SendMessage(gomock.Any(), idempotencyKey, repository.KindNotification, gomock.Any()).
		DoAndReturn(func(ctx context.Context, key string, kind repository.Kind, message []byte) error {
			var body port.OrderStatusChangedNotification
			unmarshalErr := json.Unmarshal(message, &body)
			require.NoError(t, unmarshalErr)

			require.Equal(t, port.OrderStatusChangedNotification{
				OrderID: orderID,
				UserID:  userID,
				Status:  status,
			}, body)

			return err
		}).Times(1)
}

func expectSendOrderStatusChangedNotification(
	notificationClient *mocks.MocknotificationClient,
	userID int64,
	orderID int64,
	status port.OrderStatus,
	err error,
) {
	notificationClient.EXPECT().
		SendOrderStatusChangedNotification(gomock.Any(), userID, orderID, status).
		Return(err).Times(1)
}

func marshal(t *testing.T, value any) []byte {
	t.Helper()

	data, err := json.Marshal(value)
	require.NoError(t, err)

	return data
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

func createOutboxIdempotencyKey(orderID int64, status entity.OrderStatus) string {
	return strconv.FormatInt(orderID, 10) + "_" + strconv.Itoa(int(status))
}
