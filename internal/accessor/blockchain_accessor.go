package accessor

import (
	"context"
	errors2 "errors"
	"fmt"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/multisafe/blockchain-relayer-farm/internal/config"
	"github.com/multisafe/blockchain-relayer-farm/internal/constants"
	"github.com/multisafe/blockchain-relayer-farm/internal/errors"
	types2 "github.com/multisafe/blockchain-relayer-farm/internal/types"
	"github.com/samber/do"
	"log"
	"math/big"
	"strings"
	"time"
)

type BlockchainAccessor struct {
	blockchainConfig *config.BlockchainConfig
	ethClients       map[constants.Network]ethclient.Client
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

func initializeEthClients(rpcUrls map[constants.Network]string) (map[constants.Network]ethclient.Client, error) {
	ethClients := make(map[constants.Network]ethclient.Client)

	for network, rpcUrl := range rpcUrls {
		client, err := ethclient.Dial(rpcUrl)
		if err != nil {
			return nil, &errors.AppError{
				Code:    errors.INTERNAL_SERVER_ERROR,
				Message: fmt.Sprintf("Failed to connect to Ethereum client for network %d with url %s: %v", network, rpcUrl, err),
			}
		}

		ethClients[network] = *client
	}

	return ethClients, nil
}

func (a *BlockchainAccessor) GetInstance(_ context.Context, network *constants.Network) (*ethclient.Client, error) {
	log.Printf("network %d", *network)
	client, ok := a.ethClients[*network]
	if !ok {
		return nil, &errors.AppError{
			Code:    errors.INTERNAL_SERVER_ERROR,
			Message: fmt.Sprintf("Ethereum client for network %d is not initialized", int64(*network)),
		}
	}

	return &client, nil
}

// WaitMined waits for tx to be mined on the blockchain.
// It stops waiting when the context is canceled.
func (a *BlockchainAccessor) WaitMined(ctx context.Context, network *constants.Network, txHash string) (*types.Receipt, error) {
	client, ok := a.ethClients[*network]
	if !ok {
		return nil, &errors.AppError{
			Code:    errors.INTERNAL_SERVER_ERROR,
			Message: fmt.Sprintf("Ethereum client for network %d is not initialized", network),
		}
	}

	queryTicker := time.NewTicker(time.Second)
	defer queryTicker.Stop()

	for {
		receipt, err := client.TransactionReceipt(ctx, common.HexToHash(txHash))
		if err == nil {
			return receipt, nil
		}

		if errors2.Is(err, ethereum.NotFound) {
			log.Printf("Transaction not yet mined")
		} else {
			log.Printf("Receipt retrieval failed err: %v", err)
		}

		// Wait for the next round.
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-queryTicker.C:
		}
	}
}

func (a *BlockchainAccessor) GetNonce(ctx context.Context, network *constants.Network, address *common.Address) (uint64, error) {
	if client, ok := a.ethClients[*network]; ok {
		nonce, err := client.NonceAt(ctx, *address, nil)
		if err != nil {
			return 0, &errors.AppError{
				Code:    errors.INTERNAL_SERVER_ERROR,
				Message: fmt.Sprintf("Failed to get nonce for address %s on network %d: %v", address.Hex(), network, err),
			}
		}

		return nonce, nil
	}

	return 0, &errors.AppError{
		Code:    errors.INTERNAL_SERVER_ERROR,
		Message: fmt.Sprintf("Ethereum client for network %d is not initialized", network),
	}
}

func (a *BlockchainAccessor) SubmitTransaction(ctx context.Context, network constants.Network, account *types2.Account, txConfig *types2.RelayConfig, tx *types2.RelayRequest) (*types.Transaction, error) {
	client, ok := a.ethClients[network]

	if !ok {
		return nil, &errors.AppError{
			Code:    errors.INTERNAL_SERVER_ERROR,
			Message: fmt.Sprintf("Ethereum client for network %d is not initialized", network),
		}
	}

	// estimate gas limit
	gasLimit := uint64(0)

	blockchainTo := common.HexToAddress(tx.To)
	blockchainValue, ok := new(big.Int).SetString(strings.TrimPrefix(tx.Value, "0x"), 16)
	if !ok {
		return nil, &errors.AppError{
			Code:    errors.INTERNAL_SERVER_ERROR,
			Message: fmt.Sprintf("Failed to convert value %s to big.Int", tx.Value),
		}
	}
	blockchainData := common.Hex2Bytes(strings.TrimPrefix(tx.Data, "0x"))

	blockchainTxData := types.NewTx(&types.DynamicFeeTx{
		ChainID:   big.NewInt(int64(network)),
		Nonce:     txConfig.Nonce,
		GasTipCap: txConfig.GasPrice.MaxPriorityFeePerGas,
		GasFeeCap: txConfig.GasPrice.MaxFeePerGas,
		Gas:       gasLimit,
		To:        &blockchainTo,
		Value:     blockchainValue,
		Data:      blockchainData,
	})

	// sign transaction
	signedTx, err := types.SignTx(blockchainTxData, types.NewEIP155Signer(blockchainTxData.ChainId()), account.PrivateKey)
	if err != nil {
		return nil, &errors.AppError{
			Code:    errors.INTERNAL_SERVER_ERROR,
			Message: fmt.Sprintf("Failed to sign transaction: %v", err),
		}
	}

	err = client.SendTransaction(ctx, signedTx)
	if err != nil {
		return nil, &errors.AppError{
			Code:    errors.INTERNAL_SERVER_ERROR,
			Message: fmt.Sprintf("Failed to send transaction: %v", err),
		}
	}

	return signedTx, nil
}

func (a *BlockchainAccessor) GetGasPrice(ctx context.Context, network *constants.Network) (*types2.GasPrice, error) {
	client, ok := a.ethClients[(*network)]

	if !ok {
		return nil, &errors.AppError{
			Code:    errors.INTERNAL_SERVER_ERROR,
			Message: fmt.Sprintf("Ethereum client for network %d is not initialized", network),
		}
	}

	baseFeePerGas, err := client.SuggestGasPrice(ctx)
	if err != nil {
		return nil, &errors.AppError{
			Code:    errors.INTERNAL_SERVER_ERROR,
			Message: fmt.Sprintf("Failed to get gas price for network %d: %v", *network, err),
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
	if constants.IsNetworkExpensive(*network) {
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

func (a *BlockchainAccessor) GetBalance(ctx context.Context, network constants.Network, address *common.Address) (*big.Int, error) {
	if client, ok := a.ethClients[network]; ok {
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
