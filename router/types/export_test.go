package types

import (
	"github.com/Oasis-Dex/oasis-sqs/domain"
	"github.com/osmosis-labs/osmosis/osmomath"
)

func ValidateSimulationParams(swapMethod domain.TokenSwapMethod, simulatorAddress string, slippageToleranceStr string) (osmomath.Dec, error) {
	return validateSimulationParams(swapMethod, simulatorAddress, slippageToleranceStr)
}
