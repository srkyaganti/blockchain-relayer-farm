package types

import "math/big"

type GasPrice struct {
	BaseFeePerGas        *big.Int
	MaxPriorityFeePerGas *big.Int
	MaxFeePerGas         *big.Int
}
