package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	ckafka "github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/config"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/consumer/converter"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/entity"
	"go.uber.org/zap"
)

//go:generate mockgen -source=consumer.go -destination=mocks/consumer_mocks.go -package=mocks

type (
	notifier interface {
		SendOrderStatus(
			ctx context.Context,
			notification entity.Order,
		) error
	}

	consumer interface {
		SubscribeTopics(topics []string, rebalanceCb ckafka.RebalanceCb) error
		Poll(timeoutMs int) ckafka.Event
		CommitMessage(message *ckafka.Message) ([]ckafka.TopicPartition, error)
		Seek(partition ckafka.TopicPartition, timeoutMs int) error
		Assign(partitions []ckafka.TopicPartition) error
		Unassign() error
		Close() error
	}
)

type eventPayload struct {
	UserID  int64  `json:"user_id"`
	OrderID int64  `json:"order_id"`
	Status  string `json:"status"`
}

func RunConsumer(
	ctx context.Context,
	logger *zap.Logger,
	cfg *config.Config,
	notifier notifier,
) error {
	brokers := cfg.KafkaBrokerAddrs()
	if len(brokers) == 0 {
		return errors.New("empty kafka brokers")
	}

	consumer, err := ckafka.NewConsumer(&ckafka.ConfigMap{
		"bootstrap.servers":        strings.Join(brokers, ","),
		"group.id":                 cfg.Kafka.ConsumerGroup,
		"auto.offset.reset":        "earliest",
		"enable.auto.commit":       false,
		"enable.auto.offset.store": false,
		"session.timeout.ms":       cfg.Kafka.SessionTimeout,
	})

	if err != nil {
		return err
	}

	defer func() {
		if err := consumer.Close(); err != nil {
			logger.Error("close kafka consumer", zap.Error(err))
		}
	}()

	if err := consumer.SubscribeTopics([]string{cfg.Kafka.Topic}, nil); err != nil {
		return err
	}

	logger.Info("kafka consumer started",
		zap.Strings("brokers", brokers),
		zap.String("topic", cfg.Kafka.Topic),
		zap.String("group", cfg.Kafka.ConsumerGroup),
	)

	return runConsumer(ctx, logger, cfg, notifier, consumer)
}

func runConsumer(
	ctx context.Context,
	logger *zap.Logger,
	cfg *config.Config,
	notifier notifier,
	consumer consumer,
) error {
	defer func() {
		if err := consumer.Close(); err != nil {
			logger.Error("close kafka consumer", zap.Error(err))
		}
	}()

	if err := consumer.SubscribeTopics([]string{cfg.Kafka.Topic}, nil); err != nil {
		return err
	}

	logger.Info("kafka consumer started",
		zap.Strings("brokers", cfg.KafkaBrokerAddrs()),
		zap.String("topic", cfg.Kafka.Topic),
		zap.String("group", cfg.Kafka.ConsumerGroup),
	)

	for {
		select {
		case <-ctx.Done():
			logger.Info("kafka consumer stopped", zap.Error(ctx.Err()))
			return nil
		default:
		}

		const pollTimeoutMs = 1000
		ev := consumer.Poll(pollTimeoutMs)
		if ev == nil {
			continue
		}

		switch e := ev.(type) {
		case *ckafka.Message:
			logger.Info("message fetched",
				zap.String("topic", *e.TopicPartition.Topic),
				zap.Int32("partition", e.TopicPartition.Partition),
				zap.Int64("offset", int64(e.TopicPartition.Offset)),
				zap.ByteString("key", e.Key),
				zap.ByteString("value", e.Value),
			)

			var payload eventPayload
			if err := json.Unmarshal(e.Value, &payload); err != nil {
				logger.Error("kafka message unmarshal",
					zap.Error(err),
					zap.ByteString("raw", e.Value),
				)

				continue
			}

			notification := entity.Order{
				UserID:  payload.UserID,
				OrderID: payload.OrderID,
				Status:  converter.ToOrderStatus(payload.Status),
			}

			if err := notifier.SendOrderStatus(ctx, notification); err != nil {
				logger.Error("notify order status",
					zap.Error(err),
					zap.Int64("user_id", payload.UserID),
					zap.Int64("order_id", payload.OrderID),
					zap.String("status", payload.Status),
				)

				const seekTimeoutMs = 1000
				if seekErr := consumer.Seek(e.TopicPartition, seekTimeoutMs); seekErr != nil {
					logger.Error("kafka seek for retry",
						zap.Error(seekErr),
						zap.Int32("partition", e.TopicPartition.Partition),
						zap.Int64("offset", int64(e.TopicPartition.Offset)),
					)
				}

				continue
			}

			_, err := consumer.CommitMessage(e)
			if err != nil {
				logger.Error("kafka commit",
					zap.Error(err),
					zap.Int32("partition", e.TopicPartition.Partition),
					zap.Int64("offset", int64(e.TopicPartition.Offset)),
				)

				time.Sleep(1 * time.Second)
				continue
			}

			logger.Info("message committed",
				zap.String("topic", *e.TopicPartition.Topic),
				zap.Int32("partition", e.TopicPartition.Partition),
				zap.Int64("offset", int64(e.TopicPartition.Offset)),
			)

		case ckafka.Error:
			logger.Warn("kafka poll error",
				zap.String("code", e.Code().String()),
				zap.Error(e),
			)

			time.Sleep(1 * time.Second)

		case ckafka.AssignedPartitions:
			logger.Info("kafka partitions assigned",
				zap.Any("partitions", e.Partitions),
			)

			if err := consumer.Assign(e.Partitions); err != nil {
				logger.Error("kafka assign partitions", zap.Error(err))
			}

		case ckafka.RevokedPartitions:
			logger.Info("kafka partitions revoked",
				zap.Any("partitions", e.Partitions),
			)

			if err := consumer.Unassign(); err != nil {
				logger.Error("kafka unassign partitions", zap.Error(err))
			}

		default:
		}
	}
}
