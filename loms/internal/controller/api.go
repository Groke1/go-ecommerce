package controller

import (
	lomsapi "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/controller/loms"
	productapi "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/controller/product"
	stocksapi "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/controller/stocks"
	lomspb "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/loms/v1"
	productpb "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/product/v1"
	stockspb "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/stocks/v1"
	"google.golang.org/grpc"
)

type API struct {
	productServer productpb.ProductServiceServer
	lomsServer    lomspb.LomsServer
	stocksServer  stockspb.StocksServer
}

func New(
	productService productapi.Service,
	lomsService lomsapi.Service,
	stocksService stocksapi.Service,
) *API {
	return &API{
		productServer: productapi.NewProductServer(productService),
		lomsServer:    lomsapi.NewLomsServer(lomsService),
		stocksServer:  stocksapi.NewStocksServer(stocksService),
	}
}

func (a *API) RegisterGRPC(s *grpc.Server) {
	lomspb.RegisterLomsServer(s, a.lomsServer)
	productpb.RegisterProductServiceServer(s, a.productServer)
	stockspb.RegisterStocksServer(s, a.stocksServer)
}
