package types

type RelayAttemptConfig struct {
	GasPrice *GasPrice `json:"gasPrice"`
	Nonce    uint64    `json:"nonce"`
}
