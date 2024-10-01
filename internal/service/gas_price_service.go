package service

import (
	"context"
	"github.com/multisafe/blockchain-relayer-farm/internal/accessor"
	"github.com/multisafe/blockchain-relayer-farm/internal/constants"
	errors2 "github.com/multisafe/blockchain-relayer-farm/internal/errors"
	"github.com/multisafe/blockchain-relayer-farm/internal/types"
	"github.com/samber/do"
	"log"
	"sync"
	"time"
)

type GasPriceService struct {
	blockchainAccessor *accessor.BlockchainAccessor
	gasPrices          map[constants.Network]*types.GasPrice
	refreshInterval    map[constants.Network]time.Duration
	mu                 sync.RWMutex
}

func NewGasPriceService(i *do.Injector) (*GasPriceService, error) {
	blockchainAccessor := do.MustInvoke[*accessor.BlockchainAccessor](i)

	refreshInterval := map[constants.Network]time.Duration{
		//constants.Ethereum:   16 * time.Second,
		//constants.Optimism:   8 * time.Second,
		constants.PolygonPoS: 4 * time.Second,
		//constants.Base:       4 * time.Second,
		//constants.Arbitrum:   2 * time.Second,
	}

	service := &GasPriceService{
		blockchainAccessor: blockchainAccessor,
		gasPrices:          make(map[constants.Network]*types.GasPrice),
		refreshInterval:    refreshInterval,
	}

	err := service.initialize(context.Background())
	if err != nil {
		log.Fatalf("Failed to initialize GasPriceService: %v", err)
	}

	return service, nil
}

func (s *GasPriceService) initialize(ctx context.Context) error {
	networks := constants.GetAllNetworks()

	for _, network := range networks {
		err := s.setGasPrice(ctx, &network)
		if err != nil {
			return err
		}
	}

	for network, interval := range s.refreshInterval {
		go func(network constants.Network, interval time.Duration) {
			ticker := time.NewTicker(interval)
			defer ticker.Stop()

			for {
				<-ticker.C
				err := s.setGasPrice(ctx, &network)
				if err != nil {
					log.Printf("Error updating gas prices: %v", err)
				}
			}
		}(network, interval)
	}

	return nil
}

func (s *GasPriceService) setGasPrice(ctx context.Context, network *constants.Network) error {
	gasPrice, err := s.blockchainAccessor.GetGasPrice(ctx, network)
	if err != nil {
		return err
	}

	s.mu.Lock()
	s.gasPrices[*network] = gasPrice
	s.mu.Unlock()

	return nil
}

func (s *GasPriceService) GetGasPrice(ctx context.Context, network *constants.Network) (*types.GasPrice, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	gasPrice, ok := s.gasPrices[*network]
	if !ok {
		return nil, &errors2.AppError{
			Code:    errors2.INTERNAL_SERVER_ERROR,
			Message: "Failed to get gas price",
		}
	}

	return gasPrice, nil
}
