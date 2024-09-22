package service

import (
	"context"
	"github.com/multisafe/blockchain-relayer-farm/internal/accessor"
	"github.com/multisafe/blockchain-relayer-farm/internal/config"
	"github.com/multisafe/blockchain-relayer-farm/internal/constants"
	"github.com/multisafe/blockchain-relayer-farm/internal/types"
	"github.com/samber/do"
	"log"
	"math/big"
	"time"
)

type FundingService struct {
	accountService       *AccountService
	fundingAccountConfig *config.FundingAccountConfig
	minimumBalances      map[constants.Network]*big.Int
	account              *types.Account
	blockchainAccessor   *accessor.BlockchainAccessor
}

func NewFundingService(i *do.Injector) (*FundingService, error) {
	appConfig := do.MustInvoke[*config.AppConfig](i)

	fundingAccountConfig := appConfig.FundingAccount

	minimumBalances := make(map[constants.Network]*big.Int)
	for network, balance := range fundingAccountConfig.MinimumBalance {
		minimumBalances[network] = new(big.Int).SetUint64(balance)
	}

	accountService := do.MustInvoke[*AccountService](i)
	account, err := accountService.GetHDAccounts(context.Background(), fundingAccountConfig.Mnemonic, 1)
	if err != nil {
		return nil, err
	}

	blockchainAccessor := do.MustInvoke[*accessor.BlockchainAccessor](i)

	service := &FundingService{
		accountService:       accountService,
		fundingAccountConfig: &fundingAccountConfig,
		minimumBalances:      minimumBalances,
		account:              &(*account)[0],
		blockchainAccessor:   blockchainAccessor,
	}

	ctx := context.Background()
	err = service.initialize(ctx)
	if err != nil {
		log.Fatalf("Failed to initialize FundingService: %v", err)
	}

	return service, nil
}

func (s *FundingService) initialize(ctx context.Context) error {
	isMinimumBalanceValid, err := s.validateMinimumBalance(ctx)
	if err != nil {
		return err
	}

	for network, isValid := range *isMinimumBalanceValid {
		if !isValid {
			log.Fatalf("Funding account balance is below minimum for network %d", network)
		}
	}

	go s.periodicCheckMinimumBalance(ctx)

	return nil
}

func (s *FundingService) validateMinimumBalance(ctx context.Context) (*map[constants.Network]bool, error) {
	networks := constants.GetAllNetworks()

	result := make(map[constants.Network]bool)

	for _, network := range networks {
		balance, err := s.blockchainAccessor.GetBalance(ctx, network, s.account.Address)
		if err != nil {
			log.Printf("Failed to get gas price for network %d: %v", network, err)
			continue
		}

		if balance.Cmp(s.minimumBalances[network]) < 0 {
			result[network] = false
		} else {
			result[network] = true
		}
	}

	return &result, nil
}

func (s *FundingService) periodicCheckMinimumBalance(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		<-ticker.C
		isMinimumBalanceValid, err := s.validateMinimumBalance(ctx)
		if err != nil {
			log.Printf("Failed to validate minimum balance: %v", err)
			continue
		}

		for network, isValid := range *isMinimumBalanceValid {
			if !isValid {
				// raise alarm here to notify the team
				log.Printf("Funding account balance is below minimum for network %d", network)
			}
		}
	}
}
