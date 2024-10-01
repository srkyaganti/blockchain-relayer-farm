package model

import (
	"github.com/multisafe/blockchain-relayer-farm/internal/constants"
	"github.com/multisafe/blockchain-relayer-farm/internal/types"
	"time"
)

type RelayAttempt struct {
	ID             uint
	ExternalID     string
	Network        constants.Network
	RequestID      string
	RelayerAddress string
	RelayerNonce   uint
	RelayerConfig  *types.RelayAttemptConfig `gorm:"type:json;serializer:json"`
	TxHash         string
	Status         constants.RelayAttemptStatus
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (RelayAttempt) TableName() string {
	return "relay_attempts"
}
