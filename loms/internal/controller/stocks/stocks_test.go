package stocks

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/mock/gomock"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/controller/stocks/mocks"
	stockspb "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/stocks/v1"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var errService = errors.New("service error")

func TestStocksServer_GetStock(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name          string
		req           *stockspb.GetStockRequest
		setupMocks    mocksSetupFunc
		expectedCount uint64
		expectedCode  codes.Code
	}{
		{
			name: "success",
			req:  &stockspb.GetStockRequest{Sku: 1001},
			setupMocks: func(service *mocks.MockService) {
				service.EXPECT().GetStock(gomock.Any(), uint32(1001)).
					Return(uint64(70), nil).Times(1)
			},
			expectedCount: 70,
			expectedCode:  codes.OK,
		},
		{
			name: "internal error",
			req:  &stockspb.GetStockRequest{Sku: 1002},
			setupMocks: func(service *mocks.MockService) {
				service.EXPECT().GetStock(gomock.Any(), uint32(1002)).
					Return(uint64(0), errService).Times(1)
			},
			expectedCode: codes.Internal,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			server, service := setupStocksServer(t)
			tc.setupMocks(service)
			resp, err := server.GetStock(context.Background(), tc.req)
			if tc.expectedCode != codes.OK {
				require.Error(t, err)
				require.Equal(t, tc.expectedCode, status.Code(err))
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.expectedCount, resp.GetCount())
		})
	}
}

func TestStocksServer_SetStock(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name       string
		req        *stockspb.SetStockRequest
		setupMocks mocksSetupFunc
		returnCode codes.Code
	}{
		{
			name: "success",
			req:  &stockspb.SetStockRequest{Sku: 1001, Count: 50},
			setupMocks: func(service *mocks.MockService) {
				service.EXPECT().SetStock(gomock.Any(), uint32(1001), uint64(50)).
					Return(nil).Times(1)
			},
			returnCode: codes.OK,
		},
		{
			name: "internal error",
			req:  &stockspb.SetStockRequest{Sku: 1002, Count: 51},
			setupMocks: func(service *mocks.MockService) {
				service.EXPECT().SetStock(gomock.Any(), uint32(1002), uint64(51)).
					Return(errService).Times(1)
			},
			returnCode: codes.Internal,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			server, service := setupStocksServer(t)
			tc.setupMocks(service)
			resp, err := server.SetStock(context.Background(), tc.req)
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

func setupStocksServer(t *testing.T) (
	*stocksServer,
	*mocks.MockService,
) {
	t.Helper()
	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)
	service := mocks.NewMockService(ctrl)
	server := NewStocksServer(service)
	return server, service
}
