package app

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	grpcruntime "github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	notificationskafka "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/adapter/notifications/kafka"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/config"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/controller"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/outbox"
	orderrepo "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/order"
	outboxrepo "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/outbox"
	prodrepo "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/product"
	stocksrepo "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/stocks"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/usecase/loms"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/usecase/product"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/usecase/stocks"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/migrations"
	"github.com/igoroutine-courses/microservices.ecommerce.pkg/db"
	lomssrv "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/loms/v1"
	productpb "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/product/v1"
	stockspb "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/stocks/v1"
	"github.com/igoroutine-courses/microservices.ecommerce.pkg/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
)

const (
	waitTime             = 3 * time.Second
	pgxMaxConns          = 8
	pgxMinConns          = 1
	pgxHealthCheckPeriod = 30 * time.Second
	pgxMaxConnLifetime   = 0
	pgxMaxConnIdleTime   = 5 * time.Minute
)

func Run(logger *zap.Logger, cfg *config.Config) error {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	pgxcfg, err := pgxpool.ParseConfig(cfg.ConstructPostgresURL())

	if err != nil {
		logger.Error("can not create pgxpool cfg", zap.Error(err))
		return err
	}

	pgxcfg.MaxConns = pgxMaxConns
	pgxcfg.MinConns = pgxMinConns
	pgxcfg.HealthCheckPeriod = pgxHealthCheckPeriod
	pgxcfg.MaxConnLifetime = pgxMaxConnLifetime
	pgxcfg.MaxConnIdleTime = pgxMaxConnIdleTime

	dbPool, err := pgxpool.NewWithConfig(ctx, pgxcfg)

	if err != nil {
		logger.Error("can not create pgxpool", zap.Error(err))
		return err
	}

	defer dbPool.Close()
	migrations.SetupPostgres(dbPool, logger)

	orderRepo := orderrepo.NewPostgresRepository(dbPool)
	prodRepo := prodrepo.NewPostgresRepository(dbPool)
	stocksRepo := stocksrepo.NewPostgresRepository(dbPool)
	transactor := db.NewTransactor(dbPool)
	outboxRepo := outboxrepo.NewOutbox(dbPool)

	kafkaBrokers := cfg.KafkaBrokerAddrs()

	if len(kafkaBrokers) == 0 {
		logger.Fatal("no kafka brokers configured (KAFKA_BROKERS)")
	}

	notificationPublisher := notificationskafka.NewPublisher(kafkaBrokers, cfg.Kafka.Topic)

	defer func() {
		if err := notificationPublisher.Close(); err != nil {
			logger.Error("close kafka notifier publisher", zap.Error(err))
		}
	}()

	lomsService := loms.NewLomsService(
		orderRepo,
		stocksRepo,
		transactor,
		notificationPublisher,
		outboxRepo,
	)
	productService := product.NewProductService(prodRepo)
	stocksService := stocks.NewStocksService(stocksRepo)

	api := controller.New(productService, lomsService, stocksService)

	globalOutboxHandler := func(kind outboxrepo.Kind) (outbox.KindHandler, error) {
		switch kind {
		case outboxrepo.KindNotification:
			return lomsService.OrderStatusChangedNotificationKindHandler, nil
		default:
			return nil, errors.New("unsupported outboxCore kind")
		}
	}

	outboxCore := outbox.New(logger, outboxRepo, globalOutboxHandler, cfg, transactor)

	outboxCore.Start(
		ctx,
		cfg.Outbox.Workers,
		cfg.Outbox.BatchSize,
		cfg.Outbox.FetchPeriod,
		cfg.Outbox.TTL,
	)

	go runRest(ctx, logger, cfg)
	go runGrpc(logger, cfg, api)

	<-ctx.Done()
	time.Sleep(waitTime)

	return nil
}

func runRest(ctx context.Context, logger *zap.Logger, cfg *config.Config) {
	mux := grpcruntime.NewServeMux()

	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

	address := "localhost:" + cfg.GRPC.Port

	if err := lomssrv.RegisterLomsHandlerFromEndpoint(ctx, mux, address, opts); err != nil {
		logger.Error("can not register loms gateway", zap.Error(err))
		os.Exit(-1)
	}

	if err := productpb.RegisterProductServiceHandlerFromEndpoint(ctx, mux, address, opts); err != nil {
		logger.Error("can not register product gateway", zap.Error(err))
		os.Exit(-1)
	}

	if err := stockspb.RegisterStocksHandlerFromEndpoint(ctx, mux, address, opts); err != nil {
		logger.Error("can not register stocks gateway", zap.Error(err))
		os.Exit(-1)
	}

	handler := middleware.CorsHandler(mux)

	gatewayPort := ":" + cfg.GRPC.GatewayPort

	logger.Info("gateway listening at port", zap.String("port", gatewayPort))

	if err := http.ListenAndServe(gatewayPort, handler); err != nil {
		logger.Error("gateway listen error", zap.Error(err))
	}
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
