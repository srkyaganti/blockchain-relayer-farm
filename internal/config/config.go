package config

import (
	"errors"
	"github.com/multisafe/blockchain-relayer-farm/internal/constants"
	"github.com/samber/do"
	"gopkg.in/yaml.v3"
	"os"
)

type AppConfig struct {
	Env      string         `yaml:"env"`
	Database DatabaseConfig `yaml:"database"`
	Redis    RedisConfig    `yaml:"redis"`

	FundingAccount FundingAccountConfig                `yaml:"funding_account"`
	Relayers       map[constants.Network]RelayerConfig `yaml:"relayers"`
	Blockchain     BlockchainConfig                    `yaml:"blockchain"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	Database string `yaml:"database"`
}

type RedisConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Db       int    `yaml:"db"`
	Password string `yaml:"password"`
}

type FundingAccountConfig struct {
	Mnemonic       string                       `yaml:"mnemonic"`
	MinimumBalance map[constants.Network]uint64 `yaml:"minimum_balance"`
}

type RelayerConfig struct {
	Mnemonic         string `yaml:"mnemonic"`
	MinimumBalance   uint64 `yaml:"minimum_balance"`
	MinInstanceCount uint64 `yaml:"min_instance_count"`
	MaxInstanceCount uint64 `yaml:"max_instance_count"`
}

type BlockchainConfig struct {
	RpcUrls map[constants.Network]string `yaml:"rpc_urls"`
}

func NewAppConfig(i *do.Injector) (*AppConfig, error) {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		return nil, errors.New("CONFIG_PATH env must be set")
	}

	file, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	var appConfig AppConfig
	err = yaml.Unmarshal([]byte(os.ExpandEnv(string(file))), &appConfig)

	if err != nil {
		return nil, err
	}

	return &appConfig, nil
}
