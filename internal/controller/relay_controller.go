package controller

import (
	"github.com/gin-gonic/gin"
	"github.com/multisafe/blockchain-relayer-farm/internal/service"
	"github.com/multisafe/blockchain-relayer-farm/internal/types"
	"github.com/samber/do"
)

type RelayController struct {
	relayManager *service.RelayRequestManagerService
}

func NewRelayController(i *do.Injector) (*RelayController, error) {
	relayManager := do.MustInvoke[*service.RelayRequestManagerService](i)
	return &RelayController{
		relayManager: relayManager,
	}, nil
}

func (c *RelayController) Relay(ctx *gin.Context) {
	var request types.RelayRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(400, gin.H{"error": err.Error()})
	}

	response, err := c.relayManager.Relay(ctx, &request)
	if err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(200, response)
}

func (c *RelayController) GetRelayStatus(ctx *gin.Context) {
	var request types.GetRelayStatus
	if err := ctx.ShouldBindUri(&request); err != nil {
		ctx.JSON(400, gin.H{"error": err.Error()})
	}

	response, err := c.relayManager.GetRelayStatus(ctx, &request)
	if err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(200, response)
}
