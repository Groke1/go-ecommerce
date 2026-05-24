package cart

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/mock/gomock"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/controller/cart/mocks"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
	cartpb "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/cart/api/cart/v1"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var errUnexpected = errors.New("unexpected error")

func TestCartServer_AddItem(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		req          *cartpb.AddItemRequest
		setupMocks   mocksSetupFunc
		expectedCode codes.Code
	}{
		{
			name: "success",
			req: &cartpb.AddItemRequest{
				UserId: 1,
				Sku:    15,
				Count:  7,
			},
			setupMocks: func(deps testDeps) {
				expectAddItem(deps.itemService, 1, 15, 7, nil)
			},
			expectedCode: codes.OK,
		},
		{
			name: "product not found",
			req: &cartpb.AddItemRequest{
				UserId: 1,
				Sku:    15,
				Count:  7,
			},
			setupMocks: func(deps testDeps) {
				expectAddItem(deps.itemService, 1, 15, 7, entity.ErrProductNotFound)
			},
			expectedCode: codes.NotFound,
		},
		{
			name: "insufficient stock",
			req: &cartpb.AddItemRequest{
				UserId: 1,
				Sku:    15,
				Count:  7,
			},
			setupMocks: func(deps testDeps) {
				expectAddItem(deps.itemService, 1, 15, 7, entity.ErrInsufficientStock)
			},
			expectedCode: codes.FailedPrecondition,
		},
		{
			name: "internal error",
			req: &cartpb.AddItemRequest{
				UserId: 1,
				Sku:    15,
				Count:  7,
			},
			setupMocks: func(deps testDeps) {
				expectAddItem(deps.itemService, 1, 15, 7, errUnexpected)
			},
			expectedCode: codes.Internal,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			resp, err := deps.server.AddItem(context.Background(), tc.req)

			checkCode(t, err, tc.expectedCode)

			checkResp(t, resp, tc.expectedCode)
		})
	}
}

func TestCartServer_CheckoutCart(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name            string
		req             *cartpb.CheckoutCartRequest
		setupMocks      mocksSetupFunc
		expectedCode    codes.Code
		expectedOrderID int64
	}{
		{
			name: "success",
			req: &cartpb.CheckoutCartRequest{
				UserId: 15,
			},
			setupMocks: func(deps testDeps) {
				expectCheckoutCart(deps.cartService, 15, 123, nil)
			},
			expectedCode:    codes.OK,
			expectedOrderID: 123,
		},
		{
			name: "internal error",
			req: &cartpb.CheckoutCartRequest{
				UserId: 15,
			},
			setupMocks: func(deps testDeps) {
				expectCheckoutCart(deps.cartService, 15, 0, errUnexpected)
			},
			expectedCode:    codes.Internal,
			expectedOrderID: 0,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			resp, err := deps.server.CheckoutCart(context.Background(), tc.req)

			checkCode(t, err, tc.expectedCode)

			checkResp(t, resp, tc.expectedCode)

			require.Equal(t, tc.expectedOrderID, resp.GetOrderId())
		})
	}
}

func TestCartServer_ClearCart(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		req          *cartpb.ClearCartRequest
		setupMocks   mocksSetupFunc
		expectedCode codes.Code
	}{
		{
			name: "success",
			req: &cartpb.ClearCartRequest{
				UserId: 15,
			},
			setupMocks: func(deps testDeps) {
				expectClearCart(deps.cartService, 15, nil)
			},
			expectedCode: codes.OK,
		},
		{
			name: "internal error",
			req: &cartpb.ClearCartRequest{
				UserId: 15,
			},
			setupMocks: func(deps testDeps) {
				expectClearCart(deps.cartService, 15, errUnexpected)
			},
			expectedCode: codes.Internal,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			resp, err := deps.server.ClearCart(context.Background(), tc.req)

			checkCode(t, err, tc.expectedCode)

			checkResp(t, resp, tc.expectedCode)
		})
	}
}

func TestCartServer_DeleteItem(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		req          *cartpb.DeleteItemRequest
		setupMocks   mocksSetupFunc
		expectedCode codes.Code
	}{
		{
			name: "success",
			req: &cartpb.DeleteItemRequest{
				UserId: 8,
				Sku:    14,
			},
			setupMocks: func(deps testDeps) {
				expectDeleteItem(deps.itemService, 8, 14, nil)
			},
			expectedCode: codes.OK,
		},
		{
			name: "internal error",
			req: &cartpb.DeleteItemRequest{
				UserId: 8,
				Sku:    14,
			},
			setupMocks: func(deps testDeps) {
				expectDeleteItem(deps.itemService, 8, 14, errUnexpected)
			},
			expectedCode: codes.Internal,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			resp, err := deps.server.DeleteItem(context.Background(), tc.req)

			checkCode(t, err, tc.expectedCode)

			checkResp(t, resp, tc.expectedCode)
		})
	}
}

func TestCartServer_ListCart(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		req          *cartpb.ListCartRequest
		setupMocks   mocksSetupFunc
		expectedCode codes.Code
	}{
		{
			name: "success",
			req: &cartpb.ListCartRequest{
				UserId: 10,
			},
			setupMocks: func(deps testDeps) {
				items := []entity.OrderItem{
					{SKU: 1001, Count: 2, Name: "Product 1", Price: 1500},
				}

				expectStreamContext(deps.stream, deps.ctx)
				expectListCart(deps.cartService, deps.ctx, 10, items, 3000, nil)
				expectSendListCartResponse(t, deps.stream, 1, 3000, nil)
			},
			expectedCode: codes.OK,
		},
		{
			name: "internal error",
			req: &cartpb.ListCartRequest{
				UserId: 10,
			},
			setupMocks: func(deps testDeps) {
				expectStreamContext(deps.stream, deps.ctx)
				expectListCart(deps.cartService, deps.ctx, 10, nil, 0, errUnexpected)
			},
			expectedCode: codes.Internal,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			err := deps.server.ListCart(tc.req, deps.stream)

			checkCode(t, err, tc.expectedCode)
		})
	}
}

type mocksSetupFunc func(deps testDeps)

type testDeps struct {
	server      *cartServer
	itemService *mocks.MockItemService
	cartService *mocks.MockCartsService
	stream      *mocks.MockCart_ListCartServer
	ctx         context.Context
}

func newTestDeps(t *testing.T) testDeps {
	t.Helper()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	itemService := mocks.NewMockItemService(ctrl)
	cartService := mocks.NewMockCartsService(ctrl)
	stream := mocks.NewMockCart_ListCartServer(ctrl)
	ctx := context.Background()

	return testDeps{
		server:      NewCartServer(itemService, cartService),
		itemService: itemService,
		cartService: cartService,
		stream:      stream,
		ctx:         ctx,
	}
}

func expectAddItem(
	itemService *mocks.MockItemService,
	userID int64,
	sku uint32,
	count uint32,
	err error,
) {
	itemService.EXPECT().
		AddItem(gomock.Any(), userID, sku, count).
		Return(err).Times(1)
}

func expectDeleteItem(
	itemService *mocks.MockItemService,
	userID int64,
	sku uint32,
	err error,
) {
	itemService.EXPECT().
		DeleteItem(gomock.Any(), userID, sku).
		Return(err).Times(1)
}

func expectCheckoutCart(
	cartService *mocks.MockCartsService,
	userID int64,
	orderID int64,
	err error,
) {
	cartService.EXPECT().
		CheckoutCart(gomock.Any(), userID).
		Return(orderID, err).Times(1)
}

func expectClearCart(
	cartService *mocks.MockCartsService,
	userID int64,
	err error,
) {
	cartService.EXPECT().
		ClearCart(gomock.Any(), userID).
		Return(err).Times(1)
}

func expectStreamContext(
	stream *mocks.MockCart_ListCartServer,
	ctx context.Context,
) {
	stream.EXPECT().
		Context().
		Return(ctx).Times(1)
}

func expectListCart(
	cartService *mocks.MockCartsService,
	ctx context.Context,
	userID int64,
	items []entity.OrderItem,
	totalPrice uint32,
	err error,
) {
	cartService.EXPECT().
		ListCart(ctx, userID).
		Return(items, totalPrice, err).Times(1)
}

func expectSendListCartResponse(
	t *testing.T,
	stream *mocks.MockCart_ListCartServer,
	expectedItemsLen int,
	expectedTotalPrice uint32,
	err error,
) {
	t.Helper()

	stream.EXPECT().
		Send(gomock.Any()).
		DoAndReturn(func(resp *cartpb.ListCartResponse) error {
			require.Len(t, resp.Items, expectedItemsLen)
			require.Equal(t, expectedTotalPrice, resp.TotalPrice)
			return err
		}).Times(1)
}

func checkCode(t *testing.T, actualErr error, expectedCode codes.Code) {
	t.Helper()

	if expectedCode == codes.OK {
		require.NoError(t, actualErr)
		return
	}

	require.Error(t, actualErr)
	require.Equal(t, expectedCode, status.Code(actualErr))
}

func checkResp(t *testing.T, resp interface{}, expectedCode codes.Code) {
	t.Helper()
	if expectedCode == codes.OK {
		require.NotNil(t, resp)
		return
	}
	require.Nil(t, resp)
}
