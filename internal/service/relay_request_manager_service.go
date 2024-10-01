package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"github.com/multisafe/blockchain-relayer-farm/internal/constants"
	"github.com/multisafe/blockchain-relayer-farm/internal/errors"
	"github.com/multisafe/blockchain-relayer-farm/internal/model"
	"github.com/multisafe/blockchain-relayer-farm/internal/repository"
	"github.com/multisafe/blockchain-relayer-farm/internal/types"
	"github.com/samber/do"
	"log"
	"math/big"
	"strings"
)

type RelayRequestManagerService struct {
	accountService         *AccountService
	relayRequestRepository *repository.RelayRequestRepository
	relayerService         *RelayerService
}

func NewRelayRequestManagerService(i *do.Injector) (*RelayRequestManagerService, error) {
	accountService := do.MustInvoke[*AccountService](i)
	relayRequestRepository := do.MustInvoke[*repository.RelayRequestRepository](i)
	relayerService := do.MustInvoke[*RelayerService](i)

	return &RelayRequestManagerService{
		accountService:         accountService,
		relayRequestRepository: relayRequestRepository,
		relayerService:         relayerService,
	}, nil
}

func (s *RelayRequestManagerService) generateRelayId(_ context.Context, request *types.RelayRequest) (string, error) {
	// Create a buffer to hold all the data
	var buffer bytes.Buffer

	// Write `deduplicationId`
	buffer.WriteString(request.DeduplicationId)

	// Write `network`
	network := request.Network
	buffer.WriteString(string(network))

	// Write 'from' address
	from := common.HexToAddress(request.From)
	buffer.Write(from.Bytes())

	// Write 'to' address
	to := common.HexToAddress(request.To)
	buffer.Write(to.Bytes())

	// Write `value`
	value, ok := new(big.Int).SetString(request.Value, 16)
	if !ok {
		return "", &errors.AppError{
			Code:    errors.BAD_REQUEST,
			Message: "Invalid value",
		}
	}
	buffer.Write(value.Bytes())

	// Write `data`
	data := common.Hex2Bytes(strings.TrimPrefix(request.Data, "0x"))
	buffer.Write(data)

	// Generate SHA-256 hash
	hash := sha256.Sum256(buffer.Bytes())

	// Convert to hex string
	return fmt.Sprintf("0x%s", hex.EncodeToString(hash[:])), nil
}

func (s *RelayRequestManagerService) GetRelayStatus(ctx context.Context, request *types.GetRelayStatus) (*types.RelayResponse, error) {
	relayRequest, err := s.relayRequestRepository.GetByExternalId(ctx, request.ExternalId)
	if err != nil {
		return nil, err
	}

	return &types.RelayResponse{
		Id:      relayRequest.ExternalId,
		Request: relayRequest.Request,
		Status:  relayRequest.Status,
		TxHash:  relayRequest.TxHash,
	}, nil
}

func (s *RelayRequestManagerService) Relay(ctx context.Context, request *types.RelayRequest) (*types.RelayResponse, error) {
	requestId, err := s.generateRelayId(ctx, request)
	if err != nil {
		return nil, err
	}

	exists, err := s.relayRequestRepository.ExistsByExternalId(ctx, requestId)
	if err != nil {
		return nil, err
	}

	if exists {
		relayRequest, err := s.relayRequestRepository.GetByExternalId(ctx, requestId)
		if err != nil {
			return nil, err
		}

		return &types.RelayResponse{
			Id:      relayRequest.ExternalId,
			Request: relayRequest.Request,
			Status:  relayRequest.Status,
			TxHash:  relayRequest.TxHash,
		}, nil
	}

	relayRequest := &model.RelayRequest{
		ExternalId: requestId,
		Network:    request.Network,
		Requester:  request.From,
		Request:    request,
		Status:     constants.RelayStatusPending,
	}

	relayAttempt, err := s.relayerService.TryRelay(ctx, relayRequest)
	if err != nil {
		log.Printf("Failed to relay request immediately: %v", err)
	} else {
		relayRequest.Status = constants.RelayStatusSubmitted
		relayRequest.TxHash = &relayAttempt.TxHash
	}

	err = s.relayRequestRepository.Create(ctx, relayRequest)
	if err != nil {
		return nil, err
	}

	return &types.RelayResponse{
		Id:      relayRequest.ExternalId,
		Request: relayRequest.Request,
		Status:  relayRequest.Status,
		TxHash:  relayRequest.TxHash,
	}, nil
}
