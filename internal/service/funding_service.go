package service

import (
	"context"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/multisafe/blockchain-relayer-farm/internal/accessor"
	"github.com/multisafe/blockchain-relayer-farm/internal/config"
	"github.com/multisafe/blockchain-relayer-farm/internal/constants"
	"github.com/multisafe/blockchain-relayer-farm/internal/errors"
	"github.com/multisafe/blockchain-relayer-farm/internal/types"
	"github.com/multisafe/blockchain-relayer-farm/resources/generated"
	"github.com/samber/do"
	"log"
	"math/big"
	"strings"
	"sync"
	"time"
)

type FundingService struct {
	accountService       *AccountService
	fundingAccountConfig *config.FundingAccountConfig
	minimumBalances      map[constants.Network]*big.Int
	account              *types.Account
	blockchainAccessor   *accessor.BlockchainAccessor
	multiCallAddress     common.Address
	relayerService       *RelayerService
	multiCallAbi         abi.ABI
	relayersConfig       map[constants.Network]config.RelayerConfig
	refreshInterval      map[constants.Network]time.Duration
	mu                   sync.RWMutex
}

func NewFundingService(i *do.Injector) (*FundingService, error) {
	appConfig := do.MustInvoke[*config.AppConfig](i)

	fundingAccountConfig := appConfig.FundingAccount

	minimumBalances := make(map[constants.Network]*big.Int)
	for network, balance := range fundingAccountConfig.MinimumBalance {
		minimumBalances[network] = big.NewInt(balance)
	}

	accountService := do.MustInvoke[*AccountService](i)
	account, err := accountService.GetHDAccounts(context.Background(), fundingAccountConfig.Mnemonic, 1)
	if err != nil {
		return nil, err
	}

	blockchainAccessor := do.MustInvoke[*accessor.BlockchainAccessor](i)

	relayerService := do.MustInvoke[*RelayerService](i)

	multiCallAbi, _ := abi.JSON(strings.NewReader(generated.Multicall3MetaData.ABI))

	relayersConfig := appConfig.Relayers

	refreshInterval := map[constants.Network]time.Duration{
		//constants.Ethereum:   24 * time.Second,
		//constants.Optimism:   16 * time.Second,
		constants.PolygonPoS: 8 * time.Second,
		//constants.Base:       8 * time.Second,
		//constants.Arbitrum:   4 * time.Second,
	}

	service := &FundingService{
		accountService:       accountService,
		fundingAccountConfig: &fundingAccountConfig,
		minimumBalances:      minimumBalances,
		account:              &(*account)[0],
		blockchainAccessor:   blockchainAccessor,
		multiCallAddress:     common.HexToAddress("0xcA11bde05977b3631167028862bE2a173976CA11"),
		relayerService:       relayerService,
		multiCallAbi:         multiCallAbi,
		relayersConfig:       relayersConfig,
		refreshInterval:      refreshInterval,
	}

	ctx := context.Background()
	err = service.initialize(ctx)
	if err != nil {
		log.Fatalf("Failed to initialize FundingService: %v", err)
	}

	return service, nil
}

func (s *FundingService) initialize(ctx context.Context) error {
	isMinimumBalanceValid, err := s.validateSelfMinimumBalance(ctx)
	if err != nil {
		return err
	}

	for network, isValid := range *isMinimumBalanceValid {
		if !isValid {
			log.Fatalf("Funding account balance is below minimum for network %d", network)
		}
	}

	go s.periodicCheckMinimumBalance(ctx)

	for network, interval := range s.refreshInterval {
		go func(network constants.Network, interval time.Duration) {
			ticker := time.NewTicker(interval)
			defer ticker.Stop()

			for {
				<-ticker.C
				err := s.maintainRelayerMinimumBalance(ctx, &network)
				if err != nil {
					log.Printf("Error checking relayer minimum balances: %v", err)
				}
			}
		}(network, interval)
	}

	return nil
}

func (s *FundingService) maintainRelayerMinimumBalance(ctx context.Context, network *constants.Network) error {
	log.Printf("Checking relayer minimum balance for network %d", *network)
	relayers, err := s.relayerService.GetAccounts(ctx, network)
	if err != nil {
		return err
	}

	multiCallItems := make([]generated.Multicall3Call, 0)
	for _, relayer := range *relayers {
		getEthBalancePacked, err := s.multiCallAbi.Pack("getEthBalance", relayer)
		if err != nil {
			log.Printf("Failed to pack transfer data: %v", err)
			return &errors.AppError{
				Code:    errors.INTERNAL_SERVER_ERROR,
				Message: "Failed to pack transfer data",
			}
		}

		multiCallItems = append(multiCallItems, generated.Multicall3Call{
			Target:   s.multiCallAddress,
			CallData: getEthBalancePacked,
		})
	}

	client, err := s.blockchainAccessor.GetInstance(ctx, network)
	if err != nil {
		return err
	}

	multiCall, err := generated.NewMulticall3(s.multiCallAddress, client)
	if err != nil {
		return err
	}
	multiCallResponse, err := multiCall.TryAggregate(nil, true, multiCallItems)

	eligibleRelayers := make([]common.Address, 0)

	for i, relayer := range *relayers {
		ethBalance := new(big.Int).SetBytes(multiCallResponse[i].ReturnData)
		log.Printf("Relayer %s balance: %s", relayer.Hex(), ethBalance.String())
		if ethBalance.Cmp(big.NewInt(s.relayersConfig[*network].MinimumBalance)) < 0 {
			eligibleRelayers = append(eligibleRelayers, relayer)
		}
	}

	err = s.submitMultiCallData(ctx, network, s.account, &eligibleRelayers, big.NewInt(s.relayersConfig[*network].MinimumBalance))
	if err != nil {
		return err
	}

	return nil
}

func (s *FundingService) validateSelfMinimumBalance(ctx context.Context) (*map[constants.Network]bool, error) {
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
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		<-ticker.C
		isMinimumBalanceValid, err := s.validateSelfMinimumBalance(ctx)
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

func (s *FundingService) submitMultiCallData(ctx context.Context, network *constants.Network, fundingAccount *types.Account, relayerAccounts *[]common.Address, minimumBalance *big.Int) error {
	// change this to redis
	s.mu.Lock()
	client, err := s.blockchainAccessor.GetInstance(ctx, network)
	if err != nil {
		return err
	}

	multiCall, err := generated.NewMulticall3(s.multiCallAddress, client)
	if err != nil {
		return err

	}

	// Prepare auth
	auth, err := bind.NewKeyedTransactorWithChainID(fundingAccount.PrivateKey, big.NewInt(int64(*network)))
	if err != nil {
		return &errors.AppError{
			Code:    errors.INTERNAL_SERVER_ERROR,
			Message: "Failed to create a transaction signer",
		}
	}

	// Set gas price and limit
	gasPrice, err := client.SuggestGasPrice(ctx)
	if err != nil {
		return &errors.AppError{
			Code:    errors.INTERNAL_SERVER_ERROR,
			Message: "Failed to get gas price",
		}
	}
	// Increase the gas price by 100% to fundingAccount for potential rapid changes
	gasPrice = new(big.Int).Mul(gasPrice, big.NewInt(2))
	auth.GasPrice = gasPrice

	auth.GasLimit = 100000 * uint64(len(*relayerAccounts))

	multiCallItems := make([]generated.Multicall3Call3Value, 0)
	for _, relayerAccount := range *relayerAccounts {
		multiCallItems = append(multiCallItems, generated.Multicall3Call3Value{
			Target:       relayerAccount,
			AllowFailure: true,
			CallData:     []byte{},
			Value:        minimumBalance,
		})
	}

	log.Printf("Submitting multicall data for network %d", *network)
	log.Printf("Multicall items: %d", len(multiCallItems))

	tx, err := multiCall.Aggregate3Value(auth, multiCallItems)
	if err != nil {
		log.Printf("Failed to call multicall: %v", err)
		return &errors.AppError{
			Code:    errors.INTERNAL_SERVER_ERROR,
			Message: "Failed to call multicall",
		}
	}

	log.Printf("Multicall tx hash: %s", tx.Hash().Hex())
	txReceipt, err := bind.WaitMined(ctx, client, tx)
	if err != nil {
		return err
	}

	if txReceipt.Status != 1 {
		return &errors.AppError{
			Code:    errors.INTERNAL_SERVER_ERROR,
			Message: "Transaction failed",
		}
	}

	// change this to redis
	s.mu.Unlock()
	return nil
}
