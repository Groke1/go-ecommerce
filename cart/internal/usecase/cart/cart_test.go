package cart

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/mock/gomock"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/port"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/usecase/cart/mocks"
	"github.com/stretchr/testify/require"
)

var errRepo = errors.New("repo error")
var errClient = errors.New("client error")

func TestCartService_ListCart(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		userID        int64
		setupMocks    mocksSetupFunc
		expectedItems []entity.OrderItem
		expectedTotal uint32
		expectedErr   error
	}{
		{
			name:   "success",
			userID: 42,
			setupMocks: func(deps testDeps) {
				expectGetItemsByUserID(deps.repo, 42, []entity.OrderItem{
					{SKU: 1001, Count: 2},
					{SKU: 1002, Count: 3},
				}, nil)

				expectGetProductInfo(deps.productClient, 1001, &port.ProductInfo{
					Name:  "Product Name 1",
					Price: 1500,
				}, nil)

				expectGetProductInfo(deps.productClient, 1002, &port.ProductInfo{
					Name:  "Product Name 2",
					Price: 700,
				}, nil)
			},
			expectedItems: []entity.OrderItem{
				{
					SKU:   1001,
					Count: 2,
					Name:  "Product Name 1",
					Price: 1500,
				},
				{
					SKU:   1002,
					Count: 3,
					Name:  "Product Name 2",
					Price: 700,
				},
			},
			expectedTotal: 1500*2 + 700*3,
			expectedErr:   nil,
		},
		{
			name:   "repository error",
			userID: 50,
			setupMocks: func(deps testDeps) {
				expectGetItemsByUserID(deps.repo, 50, nil, errRepo)
			},
			expectedItems: nil,
			expectedTotal: 0,
			expectedErr:   errRepo,
		},
		{
			name:   "product client error",
			userID: 64,
			setupMocks: func(deps testDeps) {
				expectGetItemsByUserID(deps.repo, 64, []entity.OrderItem{
					{SKU: 1001, Count: 2},
				}, nil)

				expectGetProductInfo(deps.productClient, 1001, nil, errClient)
			},
			expectedItems: nil,
			expectedTotal: 0,
			expectedErr:   errClient,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			items, totalPrice, err := deps.service.ListCart(context.Background(), tc.userID)

			checkError(t, err, tc.expectedErr)

			require.Equal(t, tc.expectedItems, items)
			require.Equal(t, tc.expectedTotal, totalPrice)
		})
	}
}

func TestCartService_ClearCart(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		userID     int64
		setupMocks  mocksSetupFunc
		expectedErr error
	}{
		{
			name:   "success",
			userID: 42,
			setupMocks: func(deps testDeps) {
				expectDeleteItemsByUserID(deps.repo, 42, nil)
			},
			expectedErr: nil,
		},
		{
			name:   "repository error",
			userID: 42,
			setupMocks: func(deps testDeps) {
				expectDeleteItemsByUserID(deps.repo, 42, errRepo)
			},
			expectedErr: errRepo,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			err := deps.service.ClearCart(context.Background(), tc.userID)

			checkError(t, err, tc.expectedErr)
		})
	}
}

func TestCartService_CheckoutCart(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name            string
		userID          int64
		setupMocks      mocksSetupFunc
		expectedOrderID int64
		expectedErr     error
	}{
		{
			name:   "success",
			userID: 42,
			setupMocks: func(deps testDeps) {
				cartItems := []entity.OrderItem{
					{SKU: 1001, Count: 2},
					{SKU: 1002, Count: 3},
				}

				orderItems := []port.Item{
					{SKU: 1001, Count: 2},
					{SKU: 1002, Count: 3},
				}

				expectGetItemsByUserID(deps.repo, 42, cartItems, nil)
				expectCreateOrder(deps.lomsClient, 42, orderItems, 505, nil)
				expectDeleteItemsByUserID(deps.repo, 42, nil)
			},
			expectedOrderID: 505,
			expectedErr:     nil,
		},
		{
			name:   "get items error",
			userID: 42,
			setupMocks: func(deps testDeps) {
				expectGetItemsByUserID(deps.repo, 42, nil, errRepo)
			},
			expectedOrderID: 0,
			expectedErr:     errRepo,
		},
		{
			name:   "create order error",
			userID: 42,
			setupMocks: func(deps testDeps) {
				cartItems := []entity.OrderItem{
					{SKU: 1001, Count: 2},
				}

				orderItems := []port.Item{
					{SKU: 1001, Count: 2},
				}

				expectGetItemsByUserID(deps.repo, 42, cartItems, nil)
				expectCreateOrder(deps.lomsClient, 42, orderItems, 0, errClient)
			},
			expectedOrderID: 0,
			expectedErr:     errClient,
		},
		{
			name:   "delete items error",
			userID: 42,
			setupMocks: func(deps testDeps) {
				cartItems := []entity.OrderItem{
					{SKU: 1001, Count: 2},
				}

				orderItems := []port.Item{
					{SKU: 1001, Count: 2},
				}

				expectGetItemsByUserID(deps.repo, 42, cartItems, nil)
				expectCreateOrder(deps.lomsClient, 42, orderItems, 101, nil)
				expectDeleteItemsByUserID(deps.repo, 42, errRepo)
			},
			expectedOrderID: 0,
			expectedErr:     errRepo,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			orderID, err := deps.service.CheckoutCart(context.Background(), tc.userID)

			checkError(t, err, tc.expectedErr)
			require.Equal(t, tc.expectedOrderID, orderID)
		})
	}
}

type mocksSetupFunc func(deps testDeps)

type testDeps struct {
	repo          *mocks.MockcartRepository
	productClient *mocks.MockproductClient
	lomsClient    *mocks.MocklomsClient
	service        *cartService
}

func newTestDeps(t *testing.T) testDeps {
	t.Helper()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	repo := mocks.NewMockcartRepository(ctrl)
	productClient := mocks.NewMockproductClient(ctrl)
	lomsClient := mocks.NewMocklomsClient(ctrl)

	return testDeps{
		repo:          repo,
		productClient: productClient,
		lomsClient:    lomsClient,
		service:        NewCartService(repo, productClient, lomsClient),
	}
}

func expectGetItemsByUserID(
	repo *mocks.MockcartRepository,
	userID int64,
	items []entity.OrderItem,
	err error,
) {
	repo.EXPECT().
		GetItemsByUserID(gomock.Any(), userID).
		Return(items, err).Times(1)
}

func expectDeleteItemsByUserID(
	repo *mocks.MockcartRepository,
	userID int64,
	err error,
) {
	repo.EXPECT().
		DeleteItemsByUserID(gomock.Any(), userID).
		Return(err).Times(1)
}

func expectGetProductInfo(
	productClient *mocks.MockproductClient,
	sku uint32,
	info *port.ProductInfo,
	err error,
) {
	productClient.EXPECT().
		GetProductInfo(gomock.Any(), sku).
		Return(info, err).Times(1)
}

func expectCreateOrder(
	lomsClient *mocks.MocklomsClient,
	userID int64,
	items []port.Item,
	orderID int64,
	err error,
) {
	lomsClient.EXPECT().
		CreateOrder(gomock.Any(), userID, items).
		Return(orderID, err).Times(1)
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