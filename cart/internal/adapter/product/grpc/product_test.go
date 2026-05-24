package grpc

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/mock/gomock"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/adapter/product/grpc/mocks"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/port"
	productpb "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/product/v1"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)
var errUnexpected = errors.New("unexpected error")

func TestProductClient_GetProductInfo(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		sku uint32
		setupMocks  mocksSetupFunc
		expected    *port.ProductInfo
		expectedErr error
	}{
		{
			name: "success",
			sku: 1001,
			setupMocks: func(client *mocks.MockProductServiceClient) {
				client.EXPECT().
					GetProduct(gomock.Any(), &productpb.GetProductRequest{Sku: 1001}).
					Return(&productpb.GetProductResponse{Name: "Product 1", Price: 1500}, nil).
					Times(1)
			},
			expected: &port.ProductInfo{Name: "Product 1", Price: 1500},
		},
		{
			name: "product not found",
			sku: 1001,
			setupMocks: func(client *mocks.MockProductServiceClient) {
				client.EXPECT().
					GetProduct(gomock.Any(), &productpb.GetProductRequest{Sku: 1001}).
					Return(nil, status.Error(codes.NotFound, "product not found")).
					Times(1)
			},
			expectedErr: port.ErrProductNotFound,
		},
		{
			name: "internal error",
			sku: 1002,
			setupMocks: func(client *mocks.MockProductServiceClient) {
				client.EXPECT().
					GetProduct(gomock.Any(), &productpb.GetProductRequest{Sku: 1002}).
					Return(nil, errUnexpected).
					Times(1)
			},
			expectedErr: errUnexpected,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			t.Cleanup(ctrl.Finish)
			client := mocks.NewMockProductServiceClient(ctrl)
			tc.setupMocks(client)
			adapter := NewProductClient(client)

			resp, err := adapter.GetProductInfo(context.Background(), tc.sku)

			if tc.expectedErr == nil {
				require.NoError(t, err)
				require.Equal(t, tc.expected, resp)
				return
			}
			require.Error(t, err)
			require.True(t, errors.Is(err, tc.expectedErr))
			require.Nil(t, resp)
		})
	}
}

type mocksSetupFunc func(client *mocks.MockProductServiceClient)
