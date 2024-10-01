package repository

import (
	"context"
	"errors"
	errors2 "github.com/multisafe/blockchain-relayer-farm/internal/errors"
	"github.com/multisafe/blockchain-relayer-farm/internal/model"
	"github.com/samber/do"
	"gorm.io/gorm"
)

type RelayRequestRepository struct {
	db *gorm.DB
}

func NewRelayRequestRepository(i *do.Injector) (*RelayRequestRepository, error) {
	db := do.MustInvoke[*gorm.DB](i)
	return &RelayRequestRepository{
		db: db,
	}, nil
}

func (r *RelayRequestRepository) ExistsByExternalId(ctx context.Context, externalId string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.RelayRequest{}).Where("external_id = ?", externalId).Count(&count).Error

	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *RelayRequestRepository) GetByExternalId(ctx context.Context, externalId string) (*model.RelayRequest, error) {
	request := model.RelayRequest{}
	err := r.db.WithContext(ctx).First(&request, "external_id = ?", externalId).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &errors2.AppError{
				Code:    errors2.NOT_FOUND,
				Message: "Relay request not found",
			}
		}
		return nil, err
	}

	return &request, nil
}

func (r *RelayRequestRepository) Create(ctx context.Context, relayRequest *model.RelayRequest) error {
	return r.db.WithContext(ctx).Create(relayRequest).Error
}
