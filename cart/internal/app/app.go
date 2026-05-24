package app

import (
	"context"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	grpcruntime "github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	lomsadapter "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/adapter/loms/grpc"
	productadapter "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/adapter/product/grpc"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/controller"
	repo "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/repository/cart"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/usecase/cart"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/usecase/item"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/migrations"
	cartsrv "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/cart/api/cart/v1"
	"github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/loms/v1"
	"github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/product/v1"
	stockspb "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/stocks/v1"
	"github.com/igoroutine-courses/microservices.ecommerce.pkg/middleware"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/config"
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

	cartRepo := repo.NewPostgresRepository(dbPool)

	lomsConn, err := grpc.NewClient(
		cfg.Clients.LOMSGrpcAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)

	if err != nil {
		logger.Fatal("failed to connect to server", zap.Error(err))
	}

	defer func(conn *grpc.ClientConn) {
		_ = conn.Close()
	}(lomsConn)

	productClient := productadapter.NewProductClient(
		product.NewProductServiceClient(lomsConn),
	)

	lomsClient := lomsadapter.NewLOMSClient(
		loms.NewLomsClient(lomsConn),
		stockspb.NewStocksClient(lomsConn),
	)

	itemService := item.NewItemService(cartRepo, productClient, lomsClient)
	cartService := cart.NewCartService(cartRepo, productClient, lomsClient)

	api := controller.New(itemService, cartService)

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

	if err := cartsrv.RegisterCartHandlerFromEndpoint(ctx, mux, address, opts); err != nil {
		logger.Error("can not register grpc gateway", zap.Error(err))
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
