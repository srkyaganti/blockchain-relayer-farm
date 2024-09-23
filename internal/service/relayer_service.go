package service

import (
	"context"
	"github.com/multisafe/blockchain-relayer-farm/internal/constants"
	"github.com/multisafe/blockchain-relayer-farm/internal/types"
	"github.com/multisafe/blockchain-relayer-farm/internal/types/requests"
	"github.com/samber/do"
)

type RelayerService struct {
	accountService *AccountService
	Accounts	   map[constants.Network][]types.Account
}

func NewRelayerService(i *do.Injector) (*RelayerService, error) {
	accountService := do.MustInvoke[*AccountService](i)

	service := &RelayerService{
		accountService: accountService,
	}

	return service, nil
}

func (s *RelayerService) acquireAccount

func (s *RelayerService) Relay(ctx context.Context, request *requests.RelayRequest) (*types.RelayResponse, error) {
	return nil, nil
}
