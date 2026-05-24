package config

import (
	"strings"

	"github.com/caarlos0/env/v10"
)

type (
	Config struct {
		Clients struct {
			CallbackAddr string `env:"CALLBACK_ADDR" envDefault:""`
		}
		GRPC struct {
			Port string `env:"GRPC_PORT" envDefault:"50053"`
		}

		Kafka struct {
			Brokers        string `env:"KAFKA_BROKERS" envDefault:"localhost:9092"`
			Topic          string `env:"KAFKA_NOTIFICATIONS_TOPIC" envDefault:"order_status_notifications"`
			ConsumerGroup  string `env:"KAFKA_CONSUMER_GROUP" envDefault:"notifications"`
			SessionTimeout int    `env:"KAFKA_SESSION_TIMEOUT" envDefault:"10000"`
		}
	}
)

func New() (*Config, error) {
	var cfg Config
	err := env.Parse(&cfg)
	return &cfg, err
}

func (c *Config) KafkaBrokerAddrs() []string {
	parts := strings.Split(c.Kafka.Brokers, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
