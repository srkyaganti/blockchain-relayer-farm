package service

import (
	"context"
	"github.com/multisafe/blockchain-relayer-farm/internal/accessor"
	"github.com/multisafe/blockchain-relayer-farm/internal/constants"
	"github.com/samber/do"
	"log"
	"math/big"
	"sync"
	"time"
)

type GasPriceService struct {
	blockchainAccessor *accessor.BlockchainAccessor
	gasPrices          map[constants.Network]*big.Int
	mu                 sync.RWMutex
}

func NewGasPriceService(i *do.Injector) (*GasPriceService, error) {
	blockchainAccessor := do.MustInvoke[*accessor.BlockchainAccessor](i)

	service := &GasPriceService{
		blockchainAccessor: blockchainAccessor,
		gasPrices:          make(map[constants.Network]*big.Int),
	}

	err := service.initialize(context.Background())
	if err != nil {
		log.Fatalf("Failed to initialize GasPriceService: %v", err)
	}

	return service, nil
}

func (s *GasPriceService) initialize(ctx context.Context) error {
	networks := constants.GetAllNetworks()

	// Initial load of gas prices
	err := s.loadGasPrices(ctx, networks)
	if err != nil {
		return err
	}

	// Start periodic updates
	go s.periodicUpdate(ctx, networks)

	return nil
}

func (s *GasPriceService) loadGasPrices(ctx context.Context, networks []constants.Network) error {
	for _, network := range networks {
		gasPrice, err := s.blockchainAccessor.GetGasPrice(ctx, network)
		if err != nil {
			log.Printf("Failed to get gas price for network %s: %v", network, err)
			continue
		}

		s.mu.Lock()
		s.gasPrices[network] = gasPrice
		s.mu.Unlock()
	}
	return nil
}

func (s *GasPriceService) periodicUpdate(ctx context.Context, networks []constants.Network) {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		<-ticker.C
		err := s.loadGasPrices(ctx, networks)
		if err != nil {
			log.Printf("Error updating gas prices: %v", err)
		}
	}
}

func (s *GasPriceService) GetGasPrice(network constants.Network) *big.Int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.gasPrices[network]
}
