package service

import (
	"context"
	"fmt"
	hdwallet "github.com/miguelmota/go-ethereum-hdwallet"
	"github.com/multisafe/blockchain-relayer-farm/internal/types"
	"github.com/samber/do"
)

type AccountService struct {
}

func NewAccountService(i *do.Injector) (*AccountService, error) {
	return &AccountService{}, nil
}

func (s *AccountService) GetHDAccounts(_ context.Context, mnemonic string, count uint64) (*[]types.Account, error) {
	wallet, err := hdwallet.NewFromMnemonic(mnemonic)
	if err != nil {
		return nil, err
	}

	accounts := make([]types.Account, count)

	for i := uint64(0); i < count; i++ {
		path := hdwallet.MustParseDerivationPath(fmt.Sprintf("m/44'/60'/0'/0/%d", i))
		account, err := wallet.Derive(path, false)
		if err != nil {
			return nil, err
		}

		privateKey, err := wallet.PrivateKey(account)
		if err != nil {
			return nil, err
		}

		accounts[i] = types.Account{
			Address:    &account.Address,
			PrivateKey: privateKey,
		}
	}

	return &accounts, nil
}
