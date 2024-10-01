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
	"log"
	"math/rand"
	"time"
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

func (s *RelayerService) GetAccounts(ctx context.Context, network *constants.Network) (*[]common.Address, error) {
	accounts := s.accountAddresses[*network]

	result := make([]common.Address, 0)
	for _, account := range accounts {
		result = append(result, common.HexToAddress(account))
	}
	return &result, nil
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

func (s *RelayerService) TryRelay(ctx context.Context, request *model.RelayRequest) (*model.RelayAttempt, error) {
	relayAttempt, err := s.relay(ctx, request)
	if err != nil {
		return nil, err
	}

	return relayAttempt, nil
}

func (s *RelayerService) relay(ctx context.Context, request *model.RelayRequest) (*model.RelayAttempt, error) {
	account, err := s.findAccount(ctx, request.Request)
	if err != nil {
		return nil, err
	}

	//func (a *BlockchainAccessor) SubmitTransaction(ctx context.Context, network constants.Network, account *types2.Account, txConfig *types2.RelayConfig, tx *types2.RelayRequest) (*big.Int, error) {
	gasPrice, err := s.gasPriceService.GetGasPrice(ctx, &request.Network)
	if err != nil {
		return nil, err
	}

	nonce, err := s.blockchainAccessor.GetNonce(ctx, &request.Network, account.Address)
	if err != nil {
		return nil, err
	}

	relayerConfig := &types.RelayConfig{
		GasPrice: gasPrice,
		Nonce:    nonce,
	}

	transaction, err := s.blockchainAccessor.SubmitTransaction(ctx, request.Network, account, relayerConfig, request.Request)
	if err != nil {
		return nil, err
	}

	relayAttempt := &model.RelayAttempt{
		ExternalId:     uuid.NewString(),
		Network:        request.Network,
		RequestId:      request.ExternalId,
		RelayerAddress: account.Address.Hex(),
		RelayerNonce:   nonce,
		RelayerConfig:  relayerConfig,
		TxHash:         transaction.Hash().Hex(),
		Status:         constants.RelayAttemptStatusSubmitted,
	}

	err = s.relayAttemptRepository.Create(ctx, relayAttempt)
	if err != nil {
		return nil, err
	}

	// Create a new context with cancel function
	cancellableCtx, cancel := context.WithCancel(context.Background())
	// Set a timeout (e.g., 5 minutes)
	time.AfterFunc(5*time.Minute, func() {
		log.Println("Timeout reached, cancelling context")
		cancel()
	})
	// spin up a goroutine to wait for the transaction to be mined and update the status with cancellation context
	go func() {
		err := s.watchRelayAttempt(cancellableCtx, relayAttempt)
		if err != nil {
			log.Printf("Failed to watch relay attempt: %v", err)
		}
	}()

	return relayAttempt, nil
}

func (s *RelayerService) watchRelayAttempt(ctx context.Context, request *model.RelayAttempt) error {
	//func (a *BlockchainAccessor) WaitForTransaction(ctx context.Context, network constants.Network, txHash string) (*types2.Transaction, error) {
	transactionReceipt, err := s.blockchainAccessor.WaitMined(ctx, &request.Network, request.TxHash)
	if err != nil {
		return err
	}

	var status constants.RelayAttemptStatus
	if transactionReceipt.Status == 0 {
		status = constants.RelayAttemptStatusFailed
	} else {
		status = constants.RelayAttemptStatusSuccessful
	}

	err = s.relayAttemptRepository.UpdateStatus(ctx, request.ExternalId, &status)
	if err != nil {
		return err
	}

	return nil
}
