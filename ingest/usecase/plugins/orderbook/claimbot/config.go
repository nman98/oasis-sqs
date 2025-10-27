package claimbot

import (
	"github.com/Oasis-Dex/oasis-sqs/delivery/grpc"
	authtypes "github.com/Oasis-Dex/oasis-sqs/domain/cosmos/auth/types"
	sqstx "github.com/Oasis-Dex/oasis-sqs/domain/cosmos/tx"
	"github.com/Oasis-Dex/oasis-sqs/domain/keyring"
	"github.com/Oasis-Dex/oasis-sqs/domain/mvc"
	"github.com/Oasis-Dex/oasis-sqs/log"

	txfeestypes "github.com/osmosis-labs/osmosis/v28/x/txfees/types"

	txtypes "github.com/cosmos/cosmos-sdk/types/tx"
)

// Config is the configuration for the claimbot plugin
type Config struct {
	Keyring            keyring.Keyring
	PoolsUseCase       mvc.PoolsUsecase
	OrderbookUsecase   mvc.OrderBookUsecase
	AccountQueryClient authtypes.QueryClient
	TxfeesClient       txfeestypes.QueryClient
	MsgSimulator       sqstx.MsgSimulator
	TxServiceClient    txtypes.ServiceClient
	ChainID            string
	Logger             log.Logger
}

// NewConfig creates a new Config instance.
func NewConfig(
	keyring keyring.Keyring,
	orderbookusecase mvc.OrderBookUsecase,
	poolsUseCase mvc.PoolsUsecase,
	msgSimulator sqstx.MsgSimulator,
	logger log.Logger,
	chainGRPCGatewayEndpoint string,
	chainID string,
) (*Config, error) {
	grpcClient, err := grpc.NewClient(chainGRPCGatewayEndpoint)
	if err != nil {
		return nil, err
	}

	return &Config{
		Keyring:            keyring,
		PoolsUseCase:       poolsUseCase,
		OrderbookUsecase:   orderbookusecase,
		AccountQueryClient: authtypes.NewQueryClient(grpcClient),
		MsgSimulator:       msgSimulator,
		TxServiceClient:    txtypes.NewServiceClient(grpcClient),
		Logger:             logger.Named("claimbot"),
		ChainID:            chainID,
	}, nil
}
