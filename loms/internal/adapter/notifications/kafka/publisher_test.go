package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"testing"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/adapter/notifications/kafka/mocks"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/port"
	"github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

var errWriter = errors.New("writer error")

func TestPublisher_SendOrderStatusChangedNotification(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		userID      int64
		orderID     int64
		status      port.OrderStatus
		setupMocks  mocksSetupFunc
		expectedErr error
	}{
		{
			name:    "success",
			userID:  42,
			orderID: 104,
			status:  port.OrderStatusPaid,
			setupMocks: func(writer *mocks.MockkafkaWriter) {
				expectWriteOrderStatusChangedNotification(
					t, writer, 42, 104, port.OrderStatusPaid, nil,
				)
			},
			expectedErr: nil,
		},
		{
			name:    "write error",
			userID:  42,
			orderID: 105,
			status:  port.OrderStatusAwaitingPayment,
			setupMocks: func(writer *mocks.MockkafkaWriter) {
				expectWriteOrderStatusChangedNotification(
					t, writer, 42, 105, port.OrderStatusAwaitingPayment, errWriter,
				)
			},
			expectedErr: errWriter,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			publisher, writer := setupPublisher(t)
			tc.setupMocks(writer)

			err := publisher.SendOrderStatusChangedNotification(
				context.Background(),
				tc.userID,
				tc.orderID,
				tc.status)

			checkError(t, err, tc.expectedErr)
		})
	}
}

func TestPublisher_Close(t *testing.T) {
	testCases := []struct {
		name        string
		setupMocks  mocksSetupFunc
		expectedErr error
	}{
		{
			name: "success",
			setupMocks: func(writer *mocks.MockkafkaWriter) {
				writer.EXPECT().Close().Return(nil).Times(1)
			},
			expectedErr: nil,
		},
		{
			name: "write error",
			setupMocks: func(writer *mocks.MockkafkaWriter) {
				writer.EXPECT().Close().Return(errWriter).Times(1)
			},
			expectedErr: errWriter,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			publisher, writer := setupPublisher(t)
			tc.setupMocks(writer)

			err := publisher.Close()

			checkError(t, err, tc.expectedErr)
		})
	}
}

type mocksSetupFunc func(writer *mocks.MockkafkaWriter)

func setupPublisher(t *testing.T) (*publisher, *mocks.MockkafkaWriter) {
	t.Helper()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	writer := mocks.NewMockkafkaWriter(ctrl)
	publisher := newPublisher(writer)
	return publisher, writer
}

func expectWriteOrderStatusChangedNotification(
	t *testing.T, writer *mocks.MockkafkaWriter, userID int64,
	orderID int64, status port.OrderStatus, err error,
) {
	t.Helper()

	expectedBody := port.OrderStatusChangedNotification{
		OrderID: orderID,
		UserID:  userID,
		Status:  status,
	}

	writer.EXPECT().
		WriteMessages(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, messages ...kafka.Message) error {
			require.Len(t, messages, 1)

			message := messages[0]
			require.Equal(t, []byte(strconv.FormatInt(orderID, 10)), message.Key)

			var actualBody port.OrderStatusChangedNotification
			require.NoError(t, json.Unmarshal(message.Value, &actualBody))
			require.Equal(t, expectedBody, actualBody)

			return err
		}).Times(1)
}

func checkError(t *testing.T, actualErr error, expectedErr error) {
	t.Helper()

	if expectedErr == nil {
		require.NoError(t, actualErr)
		return
	}

	require.Error(t, actualErr)
	require.True(t, errors.Is(actualErr, expectedErr))
}
