package service

import (
	"context"
	"github.com/multisafe/blockchain-relayer-farm/internal/types"
	"github.com/samber/do"
)

type AccountService struct {
}

func NewAccountService(i *do.Injector) (*AccountService, error) {
	return &AccountService{}, nil
}

func (s *AccountService) GetHDAccounts(ctx context.Context, mnemonic string, count uint64) (*[]types.Account, error) {
	return nil, nil
}
