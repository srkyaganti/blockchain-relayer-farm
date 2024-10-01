package types

import "github.com/multisafe/blockchain-relayer-farm/internal/constants"

type RelayRequest struct {
	DeduplicationId string            `json:"deduplicationId" binding:"required"`
	Network         constants.Network `json:"network" binding:"required"`
	From            string            `json:"from" binding:"required"`
	To              string            `json:"to" binding:"required"`
	Value           string            `json:"value" binding:"required"`
	Data            string            `json:"data" binding:"required"`
}

func (RelayRequest) TableName() string {
	return "relay_requests"
}
