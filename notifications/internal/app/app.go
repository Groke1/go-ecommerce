package app

import (
	"context"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/adapter/callback"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/config"
	kafkaconsumer "github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/consumer/kafka"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/controller"
	ntfsrv "github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/usecase/notifications"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

const (
	httpClientTimeout = 5 * time.Second
	waitTime          = 3 * time.Second
)

func Run(logger *zap.Logger, cfg *config.Config) {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	if len(cfg.KafkaBrokerAddrs()) == 0 {
		logger.Fatal("no kafka brokers configured (KAFKA_BROKERS)")
	}

	httpClient := &http.Client{
		Timeout: httpClientTimeout,
	}

	callbackClient := callback.New(cfg.Clients.CallbackAddr, httpClient)

	go func() {
		if err := kafkaconsumer.RunConsumer(ctx, logger, cfg, callbackClient); err != nil {
			logger.Error("kafka consumer stopped", zap.Error(err))
		}
	}()
	notificationService := ntfsrv.NewNotificationService(callbackClient)

	api := controller.New(notificationService)
	go runGrpc(logger, cfg, api)

	<-ctx.Done()
	time.Sleep(waitTime)
}

func runGrpc(logger *zap.Logger, cfg *config.Config, ctrl *controller.API) {
	port := ":" + cfg.GRPC.Port
	lis, err := net.Listen("tcp", port)

	if err != nil {
		logger.Error("can not open tcp socket", zap.Error(err))
		os.Exit(-1)
	}

	s := grpc.NewServer()
	reflection.Register(s)

	ctrl.RegisterGRPC(s)

	logger.Info("grpc server listening at port", zap.String("port", port))

	if err = s.Serve(lis); err != nil {
		logger.Error("grpc server listen error", zap.Error(err))
	}
}
