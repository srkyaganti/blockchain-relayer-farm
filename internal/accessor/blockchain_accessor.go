package accessor

import (
	"context"
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/multisafe/blockchain-relayer-farm/internal/config"
	"github.com/multisafe/blockchain-relayer-farm/internal/constants"
	"github.com/multisafe/blockchain-relayer-farm/internal/errors"
	types2 "github.com/multisafe/blockchain-relayer-farm/internal/types"
	"github.com/samber/do"
	"log"
	"math/big"
)

type BlockchainAccessor struct {
	blockchainConfig *config.BlockchainConfig
	ethClients       *map[constants.Network]*ethclient.Client
}

func NewBlockchainAccessor(i *do.Injector) (*BlockchainAccessor, error) {
	appConfig := do.MustInvoke[*config.AppConfig](i)
	blockchainConfig := appConfig.Blockchain

	ethClients, err := initializeEthClients(blockchainConfig.RpcUrls)
	if err != nil {
		log.Fatalf("Failed to initialize Ethereum clients: %v", err)
	}

	return &BlockchainAccessor{
		blockchainConfig: &appConfig.Blockchain,
		ethClients:       ethClients,
	}, nil
}

func initializeEthClients(rpcUrls map[constants.Network]string) (*map[constants.Network]*ethclient.Client, error) {
	ethClients := make(map[constants.Network]*ethclient.Client)

	for network, rpcUrl := range rpcUrls {
		client, err := ethclient.Dial(rpcUrl)
		if err != nil {
			return nil, &errors.AppError{
				Code:    errors.INTERNAL_SERVER_ERROR,
				Message: fmt.Sprintf("Failed to connect to Ethereum client for network %d with url %s: %v", network, rpcUrl, err),
			}
		}

		ethClients[network] = client
	}

	return &ethClients, nil
}

func (a *BlockchainAccessor) GetGasPrice(ctx context.Context, network constants.Network) (*types2.GasPrice, error) {
	if client, ok := (*a.ethClients)[network]; ok {
		baseFeePerGas, err := client.SuggestGasPrice(ctx)
		if err != nil {
			return nil, &errors.AppError{
				Code:    errors.INTERNAL_SERVER_ERROR,
				Message: fmt.Sprintf("Failed to get gas price for network %d: %v", network, err),
			}
		}

		maxPriorityFeePerGas, err := client.SuggestGasTipCap(ctx)
		if err != nil {
			return nil, &errors.AppError{
				Code:    errors.INTERNAL_SERVER_ERROR,
				Message: fmt.Sprintf("Failed to get gas tip cap for network %d: %v", network, err),
			}
		}

		// TODO: clean this up
		if constants.IsNetworkExpensive(network) {
			// boosted base fee per gas is 150% of the base fee per gas
			baseFeePerGas.Mul(baseFeePerGas, big.NewInt(125))
			baseFeePerGas.Div(baseFeePerGas, big.NewInt(100))

			// boosted max priority fee per gas is 200% of the max priority fee per gas
			maxPriorityFeePerGas.Mul(maxPriorityFeePerGas, big.NewInt(2))
		} else {
			// boosted base fee per gas is 150% of the base fee per gas
			baseFeePerGas.Mul(baseFeePerGas, big.NewInt(150))
			baseFeePerGas.Div(baseFeePerGas, big.NewInt(100))

			// boosted max priority fee per gas is 200% of the max priority fee per gas
			maxPriorityFeePerGas.Mul(maxPriorityFeePerGas, big.NewInt(2))
		}

		// max fee per gas is the sum of the base fee per gas and the max priority fee per gas
		maxFeePerGas := new(big.Int).Add(baseFeePerGas, maxPriorityFeePerGas)

		return &types2.GasPrice{
			BaseFeePerGas:        baseFeePerGas,
			MaxPriorityFeePerGas: maxPriorityFeePerGas,
			MaxFeePerGas:         maxFeePerGas,
		}, nil
	}

	return nil, &errors.AppError{
		Code:    errors.INTERNAL_SERVER_ERROR,
		Message: fmt.Sprintf("Ethereum client for network %d is not initialized", network),
	}
}

func (a *BlockchainAccessor) GetBalance(ctx context.Context, network constants.Network, address *common.Address) (*big.Int, error) {
	if client, ok := (*a.ethClients)[network]; ok {
		balance, err := client.BalanceAt(ctx, *address, nil)
		if err != nil {
			return nil, &errors.AppError{
				Code:    errors.INTERNAL_SERVER_ERROR,
				Message: fmt.Sprintf("Failed to get balance for address %s on network %d: %v", address.Hex(), network, err),
			}
		}

		return balance, nil
	}

	return nil, &errors.AppError{
		Code:    errors.INTERNAL_SERVER_ERROR,
		Message: fmt.Sprintf("Ethereum client for network %d is not initialized", network),
	}
}
