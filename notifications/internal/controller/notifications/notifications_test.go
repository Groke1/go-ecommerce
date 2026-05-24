package notifications

import (
	"context"
	"errors"
	"testing"

	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/controller/converter"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/controller/notifications/mocks"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/entity"
	notificationspb "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/notifications/api/v1"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestNotificationsServer_SendOrderStatusChangedNotification(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name         string
		req          *notificationspb.OrderStatusChangedNotificationRequest
		setupMocks   func(notificationService *mocks.MockNotificationService)
		expectedCode codes.Code
	}

	testCases := []testCase{
		{
			name: "internal error",
			req: &notificationspb.OrderStatusChangedNotificationRequest{
				OrderId: 101,
				UserId:  50,
				Status:  notificationspb.OrderStatus_ORDER_STATUS_NEW,
			},
			setupMocks: func(notificationService *mocks.MockNotificationService) {
				notificationService.EXPECT().
					SendOrderStatus(gomock.Any(), entity.Order{
						OrderID: int64(101),
						UserID:  int64(50),
						Status:  entity.OrderStatusNew,
					}).
					Return(errors.New("unexpected error")).Times(1)
			},
			expectedCode: codes.Internal,
		},

		{
			name: "negative order_id",
			req: &notificationspb.OrderStatusChangedNotificationRequest{
				OrderId: -101,
				UserId:  50,
				Status:  notificationspb.OrderStatus_ORDER_STATUS_PAID,
			},
			setupMocks: func(notificationService *mocks.MockNotificationService) {
			},
			expectedCode: codes.InvalidArgument,
		},
		{
			name: "negative user_id",
			req: &notificationspb.OrderStatusChangedNotificationRequest{
				OrderId: 101,
				UserId:  -50,
				Status:  notificationspb.OrderStatus_ORDER_STATUS_PAID,
			},
			setupMocks: func(notificationService *mocks.MockNotificationService) {
			},
			expectedCode: codes.InvalidArgument,
		},
	}

	statuses := []notificationspb.OrderStatus{
		notificationspb.OrderStatus_ORDER_STATUS_NEW,
		notificationspb.OrderStatus_ORDER_STATUS_CANCELLED,
		notificationspb.OrderStatus_ORDER_STATUS_AWAITING_PAYMENT,
		notificationspb.OrderStatus_ORDER_STATUS_PAID,
		notificationspb.OrderStatus_ORDER_STATUS_FAILED,
		notificationspb.OrderStatus_ORDER_STATUS_UNSPECIFIED,
	}
	for i, s := range statuses {
		testCases = append(testCases, testCase{
			name: getTestName(s),
			req: &notificationspb.OrderStatusChangedNotificationRequest{
				OrderId: int64(i * 10),
				UserId:  int64(i * 20),
				Status:  s,
			},
			setupMocks: func(notificationService *mocks.MockNotificationService) {
				notificationService.EXPECT().
					SendOrderStatus(gomock.Any(), entity.Order{
						OrderID: int64(i * 10),
						UserID:  int64(i * 20),
						Status:  converter.ToOrderStatus(s),
					}).
					Return(nil).Times(1)
			},
			expectedCode: codes.OK,
		})
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			t.Cleanup(func() {
				ctrl.Finish()
			})

			notificationService := mocks.NewMockNotificationService(ctrl)
			server := NewNotificationsServer(notificationService)

			tc.setupMocks(notificationService)

			resp, err := server.SendOrderStatusChangedNotification(context.Background(), tc.req)

			if tc.expectedCode == codes.OK {
				require.NoError(t, err)
				require.NotNil(t, resp)
				return
			}
			require.Error(t, err)
			require.Equal(t, tc.expectedCode, status.Code(err))

		})
	}
}

func getTestName(status notificationspb.OrderStatus) string {
	switch status {
	case notificationspb.OrderStatus_ORDER_STATUS_NEW:
		return "new order"
	case notificationspb.OrderStatus_ORDER_STATUS_CANCELLED:
		return "cancelled order"
	case notificationspb.OrderStatus_ORDER_STATUS_AWAITING_PAYMENT:
		return "awaiting payment"
	case notificationspb.OrderStatus_ORDER_STATUS_PAID:
		return "paid"
	case notificationspb.OrderStatus_ORDER_STATUS_FAILED:
		return "failed order"
	case notificationspb.OrderStatus_ORDER_STATUS_UNSPECIFIED:
		return "unspecified"
	default:
		return "unknown"
	}
}
