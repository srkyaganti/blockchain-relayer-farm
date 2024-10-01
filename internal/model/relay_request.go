package model

import (
	"github.com/multisafe/blockchain-relayer-farm/internal/constants"
	"github.com/multisafe/blockchain-relayer-farm/internal/types"
	"time"
)

type RelayRequest struct {
	ExternalId string
	Network    constants.Network
	Requester  string
	Request    *types.RelayRequest `gorm:"type:json;serializer:json"`
	Status     constants.RelayStatus
	TxHash     *string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
