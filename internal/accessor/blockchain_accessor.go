package accessor

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/multisafe/blockchain-relayer-farm/internal/config"
	"github.com/multisafe/blockchain-relayer-farm/internal/constants"
	"github.com/multisafe/blockchain-relayer-farm/internal/errors"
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

func (a *BlockchainAccessor) GetGasPrice(ctx context.Context, network constants.Network) (*big.Int, error) {
	if client, ok := (*a.ethClients)[network]; ok {
		gasPrice, err := client.SuggestGasPrice(ctx)
		if err != nil {
			return nil, &errors.AppError{
				Code:    errors.INTERNAL_SERVER_ERROR,
				Message: fmt.Sprintf("Failed to get gas price for network %d: %v", network, err),
			}
		}

		client.SuggestGasTipCap()

		privateKey, err := crypto.HexToECDSA("")
		publicKey := privateKey.Public()
		publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
		if !ok {
			log.Fatal("Error casting public key to ECDSA")
		}

		fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)

		signedTx, err := types.SignTx(nil, types.NewLondonSigner())

		if constants.IsExpensiveNetwork(network) {
			// Increase gas price by 50%
			gasPrice.Mul(gasPrice, big.NewInt(150))
			gasPrice.Div(gasPrice, big.NewInt(100))
		} else {
			// Increase gas price by 100%
			gasPrice.Mul(gasPrice, big.NewInt(2))
		}

		return gasPrice, nil
	}

	return nil, &errors.AppError{
		Code:    errors.INTERNAL_SERVER_ERROR,
		Message: fmt.Sprintf("Ethereum client for network %d is not initialized", network),
	}
}

func (a *BlockchainAccessor) GetBalance(ctx context.Context, network constants.Network, address common.Address) (*big.Int, error) {
	if client, ok := (*a.ethClients)[network]; ok {
		balance, err := client.BalanceAt(ctx, address, nil)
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
