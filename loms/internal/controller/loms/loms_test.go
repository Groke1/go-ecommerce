package loms

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/mock/gomock"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/controller/converter"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/controller/loms/mocks"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	lomspb "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/loms/v1"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var errService = errors.New("service error")

func TestLomsServer_CreateOrder(t *testing.T) {
	t.Parallel()

	type mocksSetupFunc func(service *mocks.MockService)
	testCases := []struct {
		name            string
		req             *lomspb.CreateOrderRequest
		setupMocks      mocksSetupFunc
		expectedOrderID int64
		expectedCode    codes.Code
	}{
		{
			name: "success",
			req: &lomspb.CreateOrderRequest{
				UserId: 42,
				Items:  []*lomspb.Item{{Sku: 1001, Count: 2}},
			},
			setupMocks: func(service *mocks.MockService) {
				service.EXPECT().CreateOrder(gomock.Any(), int64(42),
					[]entity.OrderItem{{SKU: 1001, Count: 2}}).
					Return(int64(505), nil).Times(1)
			},
			expectedOrderID: 505,
			expectedCode:    codes.OK,
		},
		{
			name: "insufficient stock",
			req: &lomspb.CreateOrderRequest{
				UserId: 43,
				Items:  []*lomspb.Item{{Sku: 1002, Count: 3}},
			},
			setupMocks: func(service *mocks.MockService) {
				service.EXPECT().CreateOrder(gomock.Any(), int64(43),
					[]entity.OrderItem{{SKU: 1002, Count: 3}}).
					Return(int64(0), entity.ErrInsufficientStock).Times(1)
			},
			expectedCode: codes.FailedPrecondition,
		},
		{
			name: "internal error",
			req: &lomspb.CreateOrderRequest{
				UserId: 44,
				Items:  []*lomspb.Item{{Sku: 1003, Count: 4}},
			},
			setupMocks: func(service *mocks.MockService) {
				service.EXPECT().CreateOrder(gomock.Any(), int64(44),
					[]entity.OrderItem{{SKU: 1003, Count: 4}}).
					Return(int64(0), errService).Times(1)
			},
			expectedCode: codes.Internal,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			server, service := setupLomsServer(t)
			tc.setupMocks(service)

			resp, err := server.CreateOrder(context.Background(), tc.req)
			if tc.expectedCode != codes.OK {
				require.Error(t, err)
				require.Equal(t, tc.expectedCode, status.Code(err))
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.expectedOrderID, resp.GetOrderId())
		})
	}
}

func TestLomsServer_GetOrder(t *testing.T) {
	t.Parallel()
	order := &entity.Order{
		ID:     77,
		UserID: 42,
		Items:  []entity.OrderItem{{SKU: 1001, Count: 2}},
		Status: entity.OrderStatusAwaitingPayment,
	}

	testCases := []struct {
		name          string
		req           *lomspb.GetOrderRequest
		setupMocks    mocksSetupFunc
		expectedOrder *entity.Order
		expectedCode  codes.Code
	}{
		{
			name: "success",
			req:  &lomspb.GetOrderRequest{OrderId: 77},
			setupMocks: func(service *mocks.MockService) {
				service.EXPECT().GetOrder(gomock.Any(), int64(77)).
					Return(order, nil).Times(1)
			},
			expectedOrder: order,
			expectedCode:  codes.OK,
		},
		{
			name: "not found",
			req:  &lomspb.GetOrderRequest{OrderId: 78},
			setupMocks: func(service *mocks.MockService) {
				service.EXPECT().GetOrder(gomock.Any(), int64(78)).
					Return(nil, entity.ErrOrderNotFound).Times(1)
			},
			expectedCode: codes.NotFound,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			server, service := setupLomsServer(t)
			tc.setupMocks(service)

			resp, err := server.GetOrder(context.Background(), tc.req)
			if tc.expectedCode != codes.OK {
				require.Error(t, err)
				require.Equal(t, tc.expectedCode, status.Code(err))
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.expectedOrder.UserID, resp.GetUserId())
			require.Equal(t, len(tc.expectedOrder.Items), len(resp.GetItems()))
			for i := 0; i < len(tc.expectedOrder.Items); i++ {
				require.Equal(t, tc.expectedOrder.Items[i].SKU, resp.GetItems()[i].GetSku())
				require.Equal(t, tc.expectedOrder.Items[i].Count, resp.GetItems()[i].GetCount())
			}
			require.Equal(t, tc.expectedOrder.Status, converter.ToOrderStatus(resp.GetStatus()))
		})
	}
}

func TestLomsServer_PayOrder(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name         string
		req          *lomspb.PayOrderRequest
		setupMocks   mocksSetupFunc
		expectedCode codes.Code
	}{
		{
			name: "success",
			req:  &lomspb.PayOrderRequest{OrderId: 77},
			setupMocks: func(service *mocks.MockService) {
				service.EXPECT().PayOrder(gomock.Any(), int64(77)).
					Return(nil).Times(1)
			},
			expectedCode: codes.OK,
		},
		{
			name: "invalid status",
			req:  &lomspb.PayOrderRequest{OrderId: 78},
			setupMocks: func(service *mocks.MockService) {
				service.EXPECT().PayOrder(gomock.Any(), int64(78)).
					Return(entity.ErrInvalidStatus).Times(1)
			},
			expectedCode: codes.FailedPrecondition,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			server, service := setupLomsServer(t)
			tc.setupMocks(service)

			resp, err := server.PayOrder(context.Background(), tc.req)
			if tc.expectedCode != codes.OK {
				require.Error(t, err)
				require.Equal(t, tc.expectedCode, status.Code(err))
				return
			}
			require.NoError(t, err)
			require.NotNil(t, resp)
		})
	}
}

func TestLomsServer_CancelOrder(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name       string
		req        *lomspb.CancelOrderRequest
		setupMocks mocksSetupFunc
		returnCode codes.Code
	}{
		{
			name: "success",
			req:  &lomspb.CancelOrderRequest{OrderId: 77},
			setupMocks: func(service *mocks.MockService) {
				service.EXPECT().CancelOrder(gomock.Any(), int64(77)).
					Return(nil).Times(1)
			},
			returnCode: codes.OK,
		},
		{
			name: "invalid status",
			req:  &lomspb.CancelOrderRequest{OrderId: 78},
			setupMocks: func(service *mocks.MockService) {
				service.EXPECT().CancelOrder(gomock.Any(), int64(78)).
					Return(entity.ErrInvalidStatus).Times(1)
			},
			returnCode: codes.FailedPrecondition,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			server, service := setupLomsServer(t)

			tc.setupMocks(service)
			resp, err := server.CancelOrder(context.Background(), tc.req)
			if tc.returnCode != codes.OK {
				require.Error(t, err)
				require.Equal(t, tc.returnCode, status.Code(err))
				return
			}

			require.NoError(t, err)
			require.NotNil(t, resp)
		})
	}
}

type mocksSetupFunc func(service *mocks.MockService)

func setupLomsServer(t *testing.T) (
	*lomsServer,
	*mocks.MockService,
) {
	t.Helper()

	ctrl := gomock.NewController(t)
	t.Cleanup(func() {
		ctrl.Finish()
	})

	service := mocks.NewMockService(ctrl)
	server := NewLomsServer(service)

	return server, service
}
