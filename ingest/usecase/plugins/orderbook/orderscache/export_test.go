package orderbookorderscache

import (
	"github.com/Oasis-Dex/oasis-sqs/domain"
	"github.com/Oasis-Dex/oasis-sqs/domain/mvc"
)

func GetOrderbooks(poolsUsecase mvc.PoolsUsecase, metadata domain.BlockPoolMetadata) ([]domain.CanonicalOrderBooksResult, error) {
	return getOrderbooks(poolsUsecase, metadata)
}
