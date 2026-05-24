package stocks

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/mock/gomock"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/usecase/stocks/mocks"
	"github.com/stretchr/testify/require"
)

var errService = errors.New("service error")

func TestStocksService_GetStock(t *testing.T) {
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
			setupMocks: func(repo *mocks.MockstocksRepository) {
				repo.EXPECT().GetStock(gomock.Any(), uint32(1001)).
					Return(uint64(70), nil).Times(1)
			},
			expectedCount: 70,
			expectedErr:   nil,
		},
		{
			name: "internal error",
			sku:  1002,
			setupMocks: func(repo *mocks.MockstocksRepository) {
				repo.EXPECT().GetStock(gomock.Any(), uint32(1002)).
					Return(uint64(0), errService).Times(1)
			},
			expectedErr: errService,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			service, repo := setupStocksService(t)
			tc.setupMocks(repo)

			count, err := service.GetStock(context.Background(), tc.sku)

			if tc.expectedErr != nil {
				require.Error(t, err)
				require.Equal(t, tc.expectedErr, err)
				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.expectedCount, count)
		})
	}
}

func TestStocksService_SetStock(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		sku         uint32
		count       uint64
		setupMocks  mocksSetupFunc
		expectedErr error
	}{
		{
			name:  "success",
			sku:   1001,
			count: 50,
			setupMocks: func(repo *mocks.MockstocksRepository) {
				repo.EXPECT().SetStock(gomock.Any(), uint32(1001), uint64(50)).
					Return(nil).Times(1)
			},
			expectedErr: nil,
		},
		{
			name:  "internal error",
			sku:   1002,
			count: 51,
			setupMocks: func(repo *mocks.MockstocksRepository) {
				repo.EXPECT().SetStock(gomock.Any(), uint32(1002), uint64(51)).
					Return(errService).Times(1)
			},
			expectedErr: errService,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			service, repo := setupStocksService(t)
			tc.setupMocks(repo)

			err := service.SetStock(context.Background(), tc.sku, tc.count)

			if tc.expectedErr != nil {
				require.Error(t, err)
				require.Equal(t, tc.expectedErr, err)
				return
			}

			require.NoError(t, err)
		})
	}
}

type mocksSetupFunc func(repo *mocks.MockstocksRepository)

func setupStocksService(t *testing.T) (*stocksService, *mocks.MockstocksRepository) {
	t.Helper()
	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	repo := mocks.NewMockstocksRepository(ctrl)
	service := NewStocksService(repo)
	return service, repo
}
