package product

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/mock/gomock"
	"github.com/stretchr/testify/require"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/usecase/product/mocks"
)

var errService = errors.New("service error")

func TestProductService_CreateProduct(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		product     entity.Product
		setupMocks  mocksSetupFunc
		expectedSKU uint32
		expectedErr error
	}{
		{
			name: "success",
			product: entity.Product{
				Name:  "Product 1",
				Price: 1000,
			},
			setupMocks: func(repo *mocks.MockproductRepository) {
				repo.EXPECT().AddProduct(gomock.Any(), entity.Product{
					Name:  "Product 1",
					Price: 1000,
				}).Return(uint32(1001), nil).Times(1)
			},
			expectedSKU: 1001,
			expectedErr: nil,
		},
		{
			name: "internal error",
			product: entity.Product{
				Name:  "Product 2",
				Price: 500,
			},
			setupMocks: func(repo *mocks.MockproductRepository) {
				repo.EXPECT().AddProduct(gomock.Any(), entity.Product{
					Name:  "Product 2",
					Price: 500,
				}).Return(uint32(0), errService).Times(1)
			},
			expectedErr: errService,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			service, repo := setupProductService(t)
			tc.setupMocks(repo)

			sku, err := service.CreateProduct(context.Background(), tc.product)

			if tc.expectedErr != nil {
				require.Error(t, err)
				require.Equal(t, tc.expectedErr, err)
				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.expectedSKU, sku)
		})
	}
}

func TestProductService_GetProduct(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		sku          uint32
		setupMocks   mocksSetupFunc
		expectedProd entity.Product
		expectedErr  error
	}{
		{
			name: "success",
			sku:  1001,
			setupMocks: func(repo *mocks.MockproductRepository) {
				repo.EXPECT().GetProduct(gomock.Any(), uint32(1001)).
					Return(entity.Product{Name: "Product 1", Price: 1000}, nil).Times(1)
			},
			expectedProd: entity.Product{Name: "Product 1", Price: 1000},
			expectedErr:  nil,
		},
		{
			name: "internal error",
			sku:  1002,
			setupMocks: func(repo *mocks.MockproductRepository) {
				repo.EXPECT().GetProduct(gomock.Any(), uint32(1002)).
					Return(entity.Product{}, errService).Times(1)
			},
			expectedErr: errService,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			service, repo := setupProductService(t)
			tc.setupMocks(repo)

			prod, err := service.GetProduct(context.Background(), tc.sku)

			if tc.expectedErr != nil {
				require.Error(t, err)
				require.Equal(t, tc.expectedErr, err)
				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.expectedProd, prod)
		})
	}
}

type mocksSetupFunc func(repo *mocks.MockproductRepository)

func setupProductService(t *testing.T) (*productService, *mocks.MockproductRepository) {
	t.Helper()
	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	repo := mocks.NewMockproductRepository(ctrl)
	service := NewProductService(repo)
	return service, repo
}
