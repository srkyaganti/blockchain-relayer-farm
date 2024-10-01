package types

type RelayConfig struct {
	GasPrice *GasPrice `json:"gasPrice"`
	Nonce    uint64    `json:"nonce"`
}
