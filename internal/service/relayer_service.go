package service

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"github.com/google/uuid"
	"github.com/multisafe/blockchain-relayer-farm/internal/accessor"
	"github.com/multisafe/blockchain-relayer-farm/internal/config"
	"github.com/multisafe/blockchain-relayer-farm/internal/constants"
	errors2 "github.com/multisafe/blockchain-relayer-farm/internal/errors"
	"github.com/multisafe/blockchain-relayer-farm/internal/model"
	"github.com/multisafe/blockchain-relayer-farm/internal/repository"
	"github.com/multisafe/blockchain-relayer-farm/internal/types"
	"github.com/samber/do"
	"math/rand"
)

type RelayerService struct {
	blockchainAccessor     *accessor.BlockchainAccessor
	relayAttemptRepository *repository.RelayAttemptRepository
	accounts               map[constants.Network]map[common.Address]types.Account
	accountAddresses       map[constants.Network][]string
	relayersConfig         map[constants.Network]config.RelayerConfig
	lockService            *LockService
	gasPriceService        *GasPriceService
}

func NewRelayerService(i *do.Injector) (*RelayerService, error) {
	blockchainAccessor := do.MustInvoke[*accessor.BlockchainAccessor](i)

	relayAttemptRepository := do.MustInvoke[*repository.RelayAttemptRepository](i)

	appConfig := do.MustInvoke[*config.AppConfig](i)
	accountService := do.MustInvoke[*AccountService](i)

	accounts := make(map[constants.Network]map[common.Address]types.Account)
	accountAddresses := make(map[constants.Network][]string)

	relayersConfig := appConfig.Relayers
	for network, relayerConfig := range relayersConfig {
		networkAccounts, err := accountService.GetHDAccounts(context.Background(), relayerConfig.Mnemonic, relayerConfig.MinInstanceCount)
		if err != nil {
			return nil, err
		}

		networkAccountsMap := make(map[common.Address]types.Account)
		networkAccountAddresses := make([]string, 0)
		for _, account := range *networkAccounts {
			networkAccountsMap[*account.Address] = account
			networkAccountAddresses = append(networkAccountAddresses, account.Address.Hex())
		}

		accounts[network] = networkAccountsMap
		accountAddresses[network] = networkAccountAddresses
	}

	lockService := do.MustInvoke[*LockService](i)
	gasPriceService := do.MustInvoke[*GasPriceService](i)

	return &RelayerService{
		blockchainAccessor:     blockchainAccessor,
		relayAttemptRepository: relayAttemptRepository,
		accounts:               accounts,
		accountAddresses:       accountAddresses,
		relayersConfig:         relayersConfig,
		lockService:            lockService,
		gasPriceService:        gasPriceService,
	}, nil
}

func (s *RelayerService) findAccount(ctx context.Context, request *types.RelayRequest) (*types.Account, error) {
	accounts := s.accountAddresses[request.Network]

	availableAccounts, err := s.lockService.GetAvailableLocks(ctx, &accounts)
	if err != nil {
		return nil, err
	}

	if len(*availableAccounts) == 0 {
		return nil, &errors2.AppError{
			Code:    errors2.INTERNAL_SERVER_ERROR,
			Message: "No available accounts",
		}
	}

	random := rand.Intn(len(*availableAccounts))
	accountAddress := (*availableAccounts)[random]
	account := s.accounts[request.Network][common.HexToAddress(accountAddress)]

	return &account, nil
}

func (s *RelayerService) relay(ctx context.Context, request *model.RelayRequest) error {
	account, err := s.findAccount(ctx, request.Request)
	if err != nil {
		return err
	}

	//func (a *BlockchainAccessor) SubmitTransaction(ctx context.Context, network constants.Network, account *types2.Account, txConfig *types2.RelayAttemptConfig, tx *types2.RelayRequest) (*big.Int, error) {
	gasPrice, err := s.gasPriceService.GetGasPrice(ctx, &request.Network)
	if err != nil {
		return err
	}

	nonce, err := s.blockchainAccessor.GetNonce(ctx, &request.Network, account.Address)
	if err != nil {
		return err
	}

	relayerConfig := &types.RelayAttemptConfig{
		GasPrice: gasPrice,
		Nonce:    nonce,
	}

	transaction, err := s.blockchainAccessor.SubmitTransaction(ctx, request.Network, account, relayerConfig, request)
	if err != nil {
		return err
	}

	err = s.relayAttemptRepository.Create(ctx, &model.RelayAttempt{
		ExternalId:     uuid.NewString(),
		Network:        request.Network,
		RequestId:      request.ExternalId,
		RelayerAddress: account.Address.Hex(),
		RelayerNonce:   nonce,
		RelayerConfig:  relayerConfig,
		TxHash:         transaction.Hash().Hex(),
		Status:         constants.RelayAttemptStatusSubmitted,
	})
	if err != nil {
		return err
	}

	// spin up a goroutine to wait for the transaction to be mined and update the status with cancellation context

	return nil
}
