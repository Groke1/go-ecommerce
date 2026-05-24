package product

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/mock/gomock"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/controller/product/mocks"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	productpb "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/product/v1"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestProductServer_CreateProduct(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name         string
		req          *productpb.CreateProductRequest
		setupMocks   mocksSetupFunc
		expectedSKU  uint32
		expectedCode codes.Code
	}{
		{
			name: "success",
			req:  &productpb.CreateProductRequest{Name: "Product 1", Price: 800},
			setupMocks: func(service *mocks.MockService) {
				service.EXPECT().CreateProduct(gomock.Any(),
					entity.Product{
						Name:  "Product 1",
						Price: 800,
					}).
					Return(uint32(1001), nil).Times(1)
			},
			expectedSKU:  1001,
			expectedCode: codes.OK,
		},
		{
			name: "internal error",
			req:  &productpb.CreateProductRequest{Name: "Product 2", Price: 1000},
			setupMocks: func(service *mocks.MockService) {
				service.EXPECT().CreateProduct(gomock.Any(),
					entity.Product{
						Name:  "Product 2",
						Price: 1000,
					}).
					Return(uint32(0), errors.New("service error")).Times(1)
			},
			expectedCode: codes.Internal,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			server, service := setupProductServer(t)
			tc.setupMocks(service)
			resp, err := server.CreateProduct(context.Background(), tc.req)
			if tc.expectedCode != codes.OK {
				require.Error(t, err)
				require.Equal(t, tc.expectedCode, status.Code(err))
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.expectedSKU, resp.GetSku())
		})
	}
}

func TestProductServer_GetProduct(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name                string
		req                 *productpb.GetProductRequest
		setupMocks          mocksSetupFunc
		expectedProductName string
		expectedPrice       uint32
		expectedCode        codes.Code
	}{
		{
			name: "success",
			req:  &productpb.GetProductRequest{Sku: 1001},
			setupMocks: func(service *mocks.MockService) {
				service.EXPECT().GetProduct(gomock.Any(), uint32(1001)).
					Return(entity.Product{Name: "Product", Price: 900}, nil).Times(1)
			},
			expectedProductName: "Product",
			expectedPrice:       900,
			expectedCode:        codes.OK,
		},
		{
			name: "product not found",
			req:  &productpb.GetProductRequest{Sku: 1002},
			setupMocks: func(service *mocks.MockService) {
				service.EXPECT().GetProduct(gomock.Any(), uint32(1002)).
					Return(entity.Product{}, entity.ErrProductNotFound).Times(1)
			},
			expectedCode: codes.NotFound,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			server, service := setupProductServer(t)
			tc.setupMocks(service)

			resp, err := server.GetProduct(context.Background(), tc.req)
			if tc.expectedCode != codes.OK {
				require.Error(t, err)
				require.Equal(t, tc.expectedCode, status.Code(err))
				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.expectedProductName, resp.GetName())
			require.Equal(t, tc.expectedPrice, resp.GetPrice())
		})
	}
}

type mocksSetupFunc func(service *mocks.MockService)

func setupProductServer(t *testing.T) (
	*productServer,
	*mocks.MockService,
) {
	t.Helper()
	ctrl := gomock.NewController(t)
	t.Cleanup(func() {
		ctrl.Finish()
	})

	service := mocks.NewMockService(ctrl)
	server := NewProductServer(service)
	return server, service
}
