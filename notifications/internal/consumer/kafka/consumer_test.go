package kafka

import (
	"context"
	"errors"
	"testing"

	ckafka "github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/config"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/consumer/kafka/mocks"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/entity"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

var errNotifier = errors.New("notifier error")
var errKafka = errors.New("kafka error")

func TestRunConsumer(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		setupMocks  mocksSetupFunc
		expectedErr error
	}{
		{
			name: "success",
			setupMocks: func(deps testDeps) {
				message := newMessage(
					"order_status_notifications",
					[]byte("1001"),
					[]byte(`{"user_id":42,"order_id":1001,"status":"paid"}`),
				)

				expectSubscribeTopics(deps.consumer, []string{"order_status_notifications"}, nil)
				expectPoll(deps.consumer, message)
				expectSendOrderStatus(deps.notifier, entity.Order{
					UserID:  42,
					OrderID: 1001,
					Status:  entity.OrderStatusPaid,
				}, nil)
				expectCommitMessage(deps.consumer, message, nil)
				expectPollAndCancel(deps.consumer, deps.cancel)
				expectClose(deps.consumer, nil)
			},
			expectedErr: nil,
		},
		{
			name: "subscribe error",
			setupMocks: func(deps testDeps) {
				expectSubscribeTopics(deps.consumer, []string{"order_status_notifications"}, errKafka)
				expectClose(deps.consumer, nil)
			},
			expectedErr: errKafka,
		},
		{
			name: "invalid json",
			setupMocks: func(deps testDeps) {
				message := newMessage(
					"order_status_notifications",
					[]byte("100"),
					[]byte(`invalid json`),
				)

				expectSubscribeTopics(deps.consumer, []string{"order_status_notifications"}, nil)
				expectPoll(deps.consumer, message)
				expectPollAndCancel(deps.consumer, deps.cancel)
				expectClose(deps.consumer, nil)
			},
			expectedErr: nil,
		},
		{
			name: "notifier error",
			setupMocks: func(deps testDeps) {
				message := newMessage(
					"order_status_notifications",
					[]byte("1001"),
					[]byte(`{"user_id":42,"order_id":1001,"status":"paid"}`),
				)

				expectSubscribeTopics(deps.consumer, []string{"order_status_notifications"}, nil)
				expectPoll(deps.consumer, message)
				expectSendOrderStatus(deps.notifier, entity.Order{
					UserID:  42,
					OrderID: 1001,
					Status:  entity.OrderStatusPaid,
				}, errNotifier)
				expectSeek(deps.consumer, message.TopicPartition, nil)
				expectPollAndCancel(deps.consumer, deps.cancel)
				expectClose(deps.consumer, nil)
			},
			expectedErr: nil,
		},
		{
			name: "notifier error and seek error",
			setupMocks: func(deps testDeps) {
				message := newMessage(
					"order_status_notifications",
					[]byte("1001"),
					[]byte(`{"user_id":42,"order_id":1001,"status":"paid"}`),
				)

				expectSubscribeTopics(deps.consumer, []string{"order_status_notifications"}, nil)
				expectPoll(deps.consumer, message)
				expectSendOrderStatus(deps.notifier, entity.Order{
					UserID:  42,
					OrderID: 1001,
					Status:  entity.OrderStatusPaid,
				}, errNotifier)
				expectSeek(deps.consumer, message.TopicPartition, errKafka)
				expectPollAndCancel(deps.consumer, deps.cancel)
				expectClose(deps.consumer, nil)
			},
			expectedErr: nil,
		},
		{
			name: "commit error",
			setupMocks: func(deps testDeps) {
				message := newMessage(
					"order_status_notifications",
					[]byte("100"),
					[]byte(`{"user_id":42,"order_id":100,"status":"cancelled"}`),
				)

				expectSubscribeTopics(deps.consumer, []string{"order_status_notifications"}, nil)
				expectPoll(deps.consumer, message)
				expectSendOrderStatus(deps.notifier, entity.Order{
					UserID:  42,
					OrderID: 100,
					Status:  entity.OrderStatusCancelled,
				}, nil)
				expectCommitMessage(deps.consumer, message, errKafka)
				expectPollAndCancel(deps.consumer, deps.cancel)
				expectClose(deps.consumer, nil)
			},
			expectedErr: nil,
		},
		{
			name: "assigned partitions",
			setupMocks: func(deps testDeps) {
				partitions := []ckafka.TopicPartition{
					{
						Topic:     new("order_status_notifications"),
						Partition: 0,
					},
				}

				expectSubscribeTopics(deps.consumer, []string{"order_status_notifications"}, nil)
				expectPoll(deps.consumer, ckafka.AssignedPartitions{
					Partitions: partitions,
				})
				expectAssign(deps.consumer, partitions, errKafka)
				expectPollAndCancel(deps.consumer, deps.cancel)
				expectClose(deps.consumer, nil)
			},
			expectedErr: nil,
		},
		{
			name: "revoked partitions",
			setupMocks: func(deps testDeps) {
				partitions := []ckafka.TopicPartition{
					{
						Topic:     new("order_status_notifications"),
						Partition: 0,
					},
				}

				expectSubscribeTopics(deps.consumer, []string{"order_status_notifications"}, nil)
				expectPoll(deps.consumer, ckafka.RevokedPartitions{
					Partitions: partitions,
				})
				expectUnassign(deps.consumer, errKafka)
				expectPollAndCancel(deps.consumer, deps.cancel)
				expectClose(deps.consumer, nil)
			},
			expectedErr: nil,
		},
		{
			name: "poll kafka error",
			setupMocks: func(deps testDeps) {
				expectSubscribeTopics(deps.consumer, []string{"order_status_notifications"}, nil)
				expectPoll(deps.consumer, ckafka.NewError(ckafka.ErrTimedOut, "timeout", false))
				expectPollAndCancel(deps.consumer, deps.cancel)
				expectClose(deps.consumer, nil)
			},
			expectedErr: nil,
		},
		{
			name: "close error",
			setupMocks: func(deps testDeps) {
				expectSubscribeTopics(deps.consumer, []string{"order_status_notifications"}, nil)
				expectPollAndCancel(deps.consumer, deps.cancel)
				expectClose(deps.consumer, errKafka)
			},
			expectedErr: nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			t.Cleanup(ctrl.Finish)

			ctx, cancel := context.WithCancel(context.Background())

			deps := testDeps{
				ctx:      ctx,
				cancel:   cancel,
				notifier: mocks.NewMocknotifier(ctrl),
				consumer: mocks.NewMockconsumer(ctrl),
			}


			tc.setupMocks(deps)

			var cfg config.Config
			cfg.Kafka.Topic = "order_status_notifications"
			err := runConsumer(
				deps.ctx,
				zap.NewNop(),
				&cfg,
				deps.notifier,
				deps.consumer,
			)

			if tc.expectedErr == nil {
				require.NoError(t, err)
				return
			}

			require.Error(t, err)
			require.True(t, errors.Is(err, tc.expectedErr))
		})
	}
}

type mocksSetupFunc func(deps testDeps)

type testDeps struct {
	ctx      context.Context
	cancel   context.CancelFunc
	notifier *mocks.Mocknotifier
	consumer *mocks.Mockconsumer
}

func expectSubscribeTopics(
	consumer *mocks.Mockconsumer,
	topics []string,
	err error,
) {
	consumer.EXPECT().SubscribeTopics(topics, nil).Return(err).Times(1)
}

func expectPoll(
	consumer *mocks.Mockconsumer,
	event ckafka.Event,
) {
	consumer.EXPECT().Poll(gomock.Any()).Return(event).Times(1)
}

func expectPollAndCancel(
	consumer *mocks.Mockconsumer,
	cancel context.CancelFunc,
) {
	consumer.EXPECT().
		Poll(gomock.Any()).
		DoAndReturn(func(timeoutMs int) ckafka.Event {
			cancel()
			return nil
		}).Times(1)
}

func expectSendOrderStatus(
	notifier *mocks.Mocknotifier,
	order entity.Order,
	err error,
) {
	notifier.EXPECT().SendOrderStatus(gomock.Any(), order).Return(err).Times(1)
}

func expectCommitMessage(
	consumer *mocks.Mockconsumer,
	message *ckafka.Message,
	err error,
) {
	consumer.EXPECT().CommitMessage(message).Return(nil, err).Times(1)
}

func expectSeek(
	consumer *mocks.Mockconsumer,
	partition ckafka.TopicPartition,
	err error,
) {
	consumer.EXPECT().Seek(partition, gomock.Any()).Return(err).Times(1)
}

func expectAssign(
	consumer *mocks.Mockconsumer,
	partitions []ckafka.TopicPartition,
	err error,
) {
	consumer.EXPECT().Assign(partitions).Return(err).Times(1)
}

func expectUnassign(
	consumer *mocks.Mockconsumer,
	err error,
) {
	consumer.EXPECT().Unassign().Return(err).Times(1)
}

func expectClose(
	consumer *mocks.Mockconsumer,
	err error,
) {
	consumer.EXPECT().Close().Return(err).Times(1)
}

func newMessage(topic string, key []byte, value []byte) *ckafka.Message {
	return &ckafka.Message{
		TopicPartition: ckafka.TopicPartition{
			Topic:     new(topic),
			Partition: 0,
			Offset:    1,
		},
		Key:   key,
		Value: value,
	}
}
