package repository

import (
	"context"
	"github.com/multisafe/blockchain-relayer-farm/internal/model"
	"github.com/samber/do"
	"gorm.io/gorm"
)

type RelayAttemptRepository struct {
	db *gorm.DB
}

func NewRelayAttemptRepository(i *do.Injector) (*RelayAttemptRepository, error) {
	db := do.MustInvoke[*gorm.DB](i)
	return &RelayAttemptRepository{
		db: db,
	}, nil
}

func (r *RelayAttemptRepository) Create(ctx context.Context, requestAttempt *model.RelayAttempt) error {
	return r.db.Create(requestAttempt).Error
}
