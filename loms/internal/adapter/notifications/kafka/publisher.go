package kafka

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/port"
	"github.com/segmentio/kafka-go"
)

//go:generate mockgen -source=publisher.go -destination=mocks/publisher_mocks.go -package=mocks

type kafkaWriter interface {
	WriteMessages(context.Context, ...kafka.Message) error
	Close() error
}

type publisher struct {
	writer kafkaWriter
}

func NewPublisher(brokers []string, topic string) *publisher {
	return newPublisher(&kafka.Writer{
		Addr:                   kafka.TCP(brokers...),
		Topic:                  topic,
		Balancer:               &kafka.Hash{},
		AllowAutoTopicCreation: true,
	})
}

// test constructor
func newPublisher(writer kafkaWriter) *publisher {
	return &publisher{
		writer: writer,
	}
}

func (p *publisher) Close() error {
	return p.writer.Close()
}

func (p *publisher) SendOrderStatusChangedNotification(
	ctx context.Context,
	userID,
	orderID int64,
	status port.OrderStatus,
) error {
	body := port.OrderStatusChangedNotification{
		OrderID: orderID,
		UserID:  userID,
		Status:  status,
	}

	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}

	return p.writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(strconv.FormatInt(orderID, 10)),
		Value: raw,
	})
}
