package service

import (
	"context"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/multisafe/blockchain-relayer-farm/internal/accessor"
	errors2 "github.com/multisafe/blockchain-relayer-farm/internal/errors"
	"github.com/multisafe/blockchain-relayer-farm/resources/generated"
	"github.com/samber/do"
	"log"
	"math/big"
	"strings"
)

type Erc20Service struct {
	blockchainAccessor *accessor.BlockchainAccessor
	erc20Abi           abi.ABI
}

func NewErc20Service(i *do.Injector) (*Erc20Service, error) {
	blockchainAccessor := do.MustInvoke[*accessor.BlockchainAccessor](i)
	erc20Abi, _ := abi.JSON(strings.NewReader(generated.ERC20MetaData.ABI))

	return &Erc20Service{
		blockchainAccessor: blockchainAccessor,
		erc20Abi:           erc20Abi,
	}, nil
}

func (s *Erc20Service) PackTransfer(_ context.Context, to *common.Address, rawValue *big.Int) ([]byte, error) {
	transferPacked, err := s.erc20Abi.Pack("transfer", *to, rawValue)
	if err != nil {
		log.Printf("Failed to pack transfer data: %v", err)
		return nil, &errors2.AppError{
			Code:    errors2.INTERNAL_SERVER_ERROR,
			Message: "Failed to pack transfer data",
		}
	}

	return transferPacked, nil
}
