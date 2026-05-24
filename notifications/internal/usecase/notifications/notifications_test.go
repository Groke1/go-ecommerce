package notifications

import (
	"context"
	"errors"
	"testing"

	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/entity"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/usecase/notifications/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

type mocksSetupFunc func(
	callbackClient *mocks.MockcallbackClient,
)

func TestNotificationService_SendOrderStatus(t *testing.T) {
	t.Parallel()

	callbackErr := errors.New("callback error")
	order := entity.Order{
		OrderID: 100,
		UserID:  42,
		Status:  entity.OrderStatusPaid,
	}

	testCases := []struct {
		name        string
		setupMocks  mocksSetupFunc
		expectedErr error
	}{
		{
			name: "success",
			setupMocks: func(callbackClient *mocks.MockcallbackClient) {
				callbackClient.EXPECT().
					SendOrderStatus(gomock.Any(), order).
					Return(nil).Times(1)
			},
			expectedErr: nil,
		},
		{
			name: "callback error",
			setupMocks: func(callbackClient *mocks.MockcallbackClient) {
				callbackClient.EXPECT().
					SendOrderStatus(gomock.Any(), order).
					Return(callbackErr).Times(1)
			},
			expectedErr: callbackErr,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			t.Cleanup(func() {
				ctrl.Finish()
			})

			callbackClient := mocks.NewMockcallbackClient(ctrl)
			tc.setupMocks(callbackClient)

			service := NewNotificationService(callbackClient)

			err := service.SendOrderStatus(context.Background(), order)

			if tc.expectedErr == nil {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			require.True(t, errors.Is(err, tc.expectedErr))
		})
	}
}
