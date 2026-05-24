package stocks

import (
	"context"

	stockspb "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/stocks/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

//go:generate mockgen -source=stocks.go -destination=mocks/stocks_mocks.go -package=mocks

type (
	Service interface {
		GetStock(ctx context.Context, sku uint32) (count uint64, err error)
		SetStock(ctx context.Context, sku uint32, count uint64) error
	}
)

var _ stockspb.StocksServer = (*stocksServer)(nil)

type stocksServer struct {
	stocksService Service
}

func NewStocksServer(stocksService Service) *stocksServer {
	return &stocksServer{
		stocksService: stocksService,
	}
}

func (s *stocksServer) GetStock(ctx context.Context, req *stockspb.GetStockRequest) (*stockspb.GetStockResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "%v", err)
	}

	count, err := s.stocksService.GetStock(ctx, req.GetSku())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	return &stockspb.GetStockResponse{
		Count: count,
	}, nil
}

func (s *stocksServer) SetStock(ctx context.Context, req *stockspb.SetStockRequest) (*emptypb.Empty, error) {
	if err := req.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "%v", err)
	}

	if err := s.stocksService.SetStock(ctx, req.GetSku(), req.GetCount()); err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	return &emptypb.Empty{}, nil
}
