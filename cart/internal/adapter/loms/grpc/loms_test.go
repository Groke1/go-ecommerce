package grpc

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/mock/gomock"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/adapter/loms/grpc/mocks"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/port"
	lomspb "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/loms/v1"
	stockspb "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/stocks/v1"
	"github.com/stretchr/testify/require"
)

var errStocks = errors.New("stocks error")
var errCreateOrder = errors.New("create order error")

func TestLomsClient_GetStocks(t *testing.T) {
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
				expectGetStock(deps.stocksClient, 1001, 77, nil)
			},
			expectedCount: 77,
			expectedErr:   nil,
		},
		{
			name: "error",
			sku:  1001,
			setupMocks: func(deps testDeps) {
				expectGetStock(deps.stocksClient, 1001, 0, errStocks)
			},
			expectedCount: 0,
			expectedErr:   errStocks,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			count, err := deps.adapter.GetStocks(context.Background(), tc.sku)

			checkError(t, err, tc.expectedErr)

			if tc.expectedErr != nil {
				require.Zero(t, count)
				return
			}

			require.Equal(t, tc.expectedCount, count)
		})
	}
}

func TestLomsClient_CreateOrder(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name            string
		userID          int64
		items           []port.Item
		setupMocks      mocksSetupFunc
		expectedOrderID int64
		expectedErr     error
	}{
		{
			name:   "success",
			userID: 42,
			items: []port.Item{
				{SKU: 1001, Count: 2},
				{SKU: 1002, Count: 1},
			},
			setupMocks: func(deps testDeps) {
				expectCreateOrder(deps.lomsClient, 42, []*lomspb.Item{
					{Sku: 1001, Count: 2},
					{Sku: 1002, Count: 1},
				}, 505, nil)
			},
			expectedOrderID: 505,
			expectedErr:     nil,
		},
		{
			name:   "error",
			userID: 42,
			items: []port.Item{
				{SKU: 1001, Count: 2},
				{SKU: 1002, Count: 1},
			},
			setupMocks: func(deps testDeps) {
				expectCreateOrder(deps.lomsClient, 42, []*lomspb.Item{
					{Sku: 1001, Count: 2},
					{Sku: 1002, Count: 1},
				}, 508, errCreateOrder)
			},
			expectedOrderID: 0,
			expectedErr:     errCreateOrder,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			orderID, err := deps.adapter.CreateOrder(context.Background(), tc.userID, tc.items)

			checkError(t, err, tc.expectedErr)

			if tc.expectedErr != nil {
				require.Zero(t, orderID)
				return
			}

			require.Equal(t, tc.expectedOrderID, orderID)
		})
	}
}

type mocksSetupFunc func(deps testDeps)

type testDeps struct {
	lomsClient   *mocks.MockLomsClient
	stocksClient *mocks.MockStocksClient
	adapter      *lomsClienet
}

func newTestDeps(t *testing.T) testDeps {
	t.Helper()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	lomsClient := mocks.NewMockLomsClient(ctrl)
	stocksClient := mocks.NewMockStocksClient(ctrl)

	return testDeps{
		lomsClient:   lomsClient,
		stocksClient: stocksClient,
		adapter:      NewLOMSClient(lomsClient, stocksClient),
	}
}

func expectGetStock(
	stocksClient *mocks.MockStocksClient,
	sku uint32,
	count uint64,
	err error,
) {
	stocksClient.EXPECT().
		GetStock(gomock.Any(), &stockspb.GetStockRequest{Sku: sku}).
		Return(&stockspb.GetStockResponse{Count: count}, err).Times(1)
}

func expectCreateOrder(
	lomsClient *mocks.MockLomsClient,
	userID int64,
	items []*lomspb.Item,
	orderID int64,
	err error,
) {
	lomsClient.EXPECT().
		CreateOrder(gomock.Any(), &lomspb.CreateOrderRequest{
			UserId: userID,
			Items:  items,
		}).
		Return(&lomspb.CreateOrderResponse{OrderId: orderID}, err).Times(1)
}

func checkError(t *testing.T, actualErr error, expectedErr error) {
	t.Helper()

	if expectedErr == nil {
		require.NoError(t, actualErr)
		return
	}

	require.Error(t, actualErr)
	require.EqualError(t, actualErr, expectedErr.Error())
}