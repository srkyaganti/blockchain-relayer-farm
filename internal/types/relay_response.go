package types

import "github.com/multisafe/blockchain-relayer-farm/internal/constants"

type RelayResponse struct {
	Id      string                `json:"id"`
	Request *RelayRequest         `json:"request"`
	Status  constants.RelayStatus `json:"status"`
	TxHash  *string               `json:"txHash"`
}
