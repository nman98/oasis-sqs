package orderbookorderscache

import (
	"github.com/Oasis-Dex/oasis-sqs/domain/mvc"
	orderbookdomain "github.com/Oasis-Dex/oasis-sqs/domain/orderbook"
	passthroughdomain "github.com/Oasis-Dex/oasis-sqs/domain/passthrough"
	"github.com/Oasis-Dex/oasis-sqs/log"
)

type Config struct {
	OrderbookRepository   orderbookdomain.OrderBookRepository
	PoolsUsecase          mvc.PoolsUsecase
	Logger                log.Logger
	PassthroughGRPCClient passthroughdomain.PassthroughGRPCClient
}

func NewConfig(
	orderbookRepository orderbookdomain.OrderBookRepository,
	poolsUsecase mvc.PoolsUsecase,
	logger log.Logger,
	passthroughGRPCClient passthroughdomain.PassthroughGRPCClient,
) *Config {
	return &Config{
		OrderbookRepository:   orderbookRepository,
		PoolsUsecase:          poolsUsecase,
		Logger:                logger,
		PassthroughGRPCClient: passthroughGRPCClient,
	}
}
