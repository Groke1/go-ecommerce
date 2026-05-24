package item

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/mock/gomock"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/port"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/usecase/item/mocks"
	"github.com/stretchr/testify/require"
)

var errRepo = errors.New("repo error")
var errClient = errors.New("client error")

func TestItemService_AddItem(t *testing.T) {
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
				expectGetProductInfo(deps.productClient, 1001, &port.ProductInfo{
					Name:  "Product 1",
					Price: 1000,
				}, nil)

				expectGetStocks(deps.lomsClient, 1001, 54, nil)
				expectAddItem(deps.repo, 42, 1001, 10, nil)
			},
			expectedErr: nil,
		},
		{
			name:   "get product info error",
			userID: 42,
			sku:    1001,
			count:  10,
			setupMocks: func(deps testDeps) {
				expectGetProductInfo(deps.productClient, 1001, &port.ProductInfo{}, port.ErrProductNotFound)
			},
			expectedErr: entity.ErrProductNotFound,
		},
		{
			name:   "get stocks error",
			userID: 42,
			sku:    1001,
			count:  10,
			setupMocks: func(deps testDeps) {
				expectGetProductInfo(deps.productClient, 1001, &port.ProductInfo{
					Name:  "Product 1",
					Price: 1000,
				}, nil)

				expectGetStocks(deps.lomsClient, 1001, 0, errClient)
			},
			expectedErr: errClient,
		},
		{
			name:   "add item error",
			userID: 42,
			sku:    1001,
			count:  10,
			setupMocks: func(deps testDeps) {
				expectGetProductInfo(deps.productClient, 1001, &port.ProductInfo{
					Name:  "Product 1",
					Price: 1000,
				}, nil)

				expectGetStocks(deps.lomsClient, 1001, 54, nil)
				expectAddItem(deps.repo, 42, 1001, 10, errRepo)
			},
			expectedErr: errRepo,
		},
		{
			name:   "insufficient stock",
			userID: 42,
			sku:    1001,
			count:  100,
			setupMocks: func(deps testDeps) {
				expectGetProductInfo(deps.productClient, 1001, &port.ProductInfo{
					Name:  "Product 1",
					Price: 1000,
				}, nil)

				expectGetStocks(deps.lomsClient, 1001, 54, nil)
			},
			expectedErr: entity.ErrInsufficientStock,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			err := deps.service.AddItem(context.Background(), tc.userID, tc.sku, tc.count)

			checkError(t, err, tc.expectedErr)
		})
	}
}

func TestItemService_DeleteItem(t *testing.T) {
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
				expectDeleteItem(deps.repo, 42, 1001, nil)
			},
			expectedErr: nil,
		},
		{
			name:   "delete item error",
			userID: 42,
			sku:    1001,
			setupMocks: func(deps testDeps) {
				expectDeleteItem(deps.repo, 42, 1001, errRepo)
			},
			expectedErr: errRepo,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			err := deps.service.DeleteItem(context.Background(), tc.userID, tc.sku)

			checkError(t, err, tc.expectedErr)
		})
	}
}

type mocksSetupFunc func(deps testDeps)

type testDeps struct {
	repo          *mocks.MockcartRepository
	productClient *mocks.MockproductClient
	lomsClient    *mocks.MocklomsClient
	service        *itemService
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
		service:        NewItemService(repo, productClient, lomsClient),
	}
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

func expectGetStocks(
	lomsClient *mocks.MocklomsClient,
	sku uint32,
	stocks uint64,
	err error,
) {
	lomsClient.EXPECT().
		GetStocks(gomock.Any(), sku).
		Return(stocks, err).Times(1)
}

func expectAddItem(
	repo *mocks.MockcartRepository,
	userID int64,
	sku uint32,
	count uint32,
	err error,
) {
	repo.EXPECT().
		AddItem(gomock.Any(), userID, sku, count).
		Return(err).Times(1)
}

func expectDeleteItem(
	repo *mocks.MockcartRepository,
	userID int64,
	sku uint32,
	err error,
) {
	repo.EXPECT().
		DeleteItem(gomock.Any(), userID, sku).
		Return(err).Times(1)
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