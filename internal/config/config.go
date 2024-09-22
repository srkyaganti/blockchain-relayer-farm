package config

import (
	"errors"
	"github.com/samber/do"
	"gopkg.in/yaml.v3"
	"os"
)

type AppConfig struct {
	Env string `yaml:"env"`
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
