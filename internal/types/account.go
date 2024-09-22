package types

import "github.com/ethereum/go-ethereum/common"

type Account struct {
	Address    common.Address
	PrivateKey string
}
