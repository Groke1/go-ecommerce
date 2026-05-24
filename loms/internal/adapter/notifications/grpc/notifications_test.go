package grpc

import (
	"context"
	"errors"
	"testing"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/adapter/notifications/grpc/mocks"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/port"
	notifications "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/notifications/api/v1"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/protobuf/types/known/emptypb"
)

var errUnexpected = errors.New("unexpected error")

func TestProductClient_GetProductInfo(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name        string
		userID      int64
		orderID     int64
		status      port.OrderStatus
		setupMocks  mocksSetupFunc
		expectedErr error
	}

	testCases := []testCase{
		{
			name:    "error",
			userID:  42,
			orderID: 101,
			status:  port.OrderStatusCancelled,
			setupMocks: func(client *mocks.MockNotificationsClient) {
				client.EXPECT().
					SendOrderStatusChangedNotification(gomock.Any(),
						&notifications.OrderStatusChangedNotificationRequest{
							UserId:  42,
							OrderId: 101,
							Status:  notifications.OrderStatus_ORDER_STATUS_CANCELLED,
						}).
					Return(&emptypb.Empty{}, errUnexpected).
					Times(1)
			},
			expectedErr: errUnexpected,
		},
	}

	statuses := []port.OrderStatus{
		port.OrderStatusNew,
		port.OrderStatusAwaitingPayment,
		port.OrderStatusCancelled,
		port.OrderStatusUnspecified,
		port.OrderStatusPaid,
		port.OrderStatusFailed,
	}

	for i, s := range statuses {
		testCases = append(testCases, testCase{
			name:    getTestName(s),
			userID:  int64(i * 10),
			orderID: int64(i * 20),
			status:  s,
			setupMocks: func(client *mocks.MockNotificationsClient) {
				client.EXPECT().
					SendOrderStatusChangedNotification(gomock.Any(),
						&notifications.OrderStatusChangedNotificationRequest{
							UserId:  int64(i * 10),
							OrderId: int64(i * 20),
							Status:  FromOrderStatus(s),
						}).
					Return(&emptypb.Empty{}, nil).
					Times(1)
			},
			expectedErr: nil,
		})
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			t.Cleanup(ctrl.Finish)
			client := mocks.NewMockNotificationsClient(ctrl)
			tc.setupMocks(client)
			adapter := NewNotificationsClient(client)

			err := adapter.SendOrderStatusChangedNotification(context.Background(), tc.userID, tc.orderID, tc.status)

			if tc.expectedErr == nil {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			require.True(t, errors.Is(err, tc.expectedErr))
		})
	}
}

type mocksSetupFunc func(client *mocks.MockNotificationsClient)

func getTestName(status port.OrderStatus) string {
	switch status {
	case port.OrderStatusNew:
		return "new order"
	case port.OrderStatusCancelled:
		return "cancelled order"
	case port.OrderStatusAwaitingPayment:
		return "awaiting payment"
	case port.OrderStatusPaid:
		return "paid"
	case port.OrderStatusFailed:
		return "failed"
	case port.OrderStatusUnspecified:
		return "unspecified"
	default:
		return "unknown"
	}
}
