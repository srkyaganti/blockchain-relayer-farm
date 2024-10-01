package router

import (
	"context"
	"github.com/gin-gonic/gin"
	"github.com/multisafe/blockchain-relayer-farm/internal/config"
	"github.com/multisafe/blockchain-relayer-farm/internal/controller"
	"github.com/samber/do"
	"net/http"
)

type Router struct {
	appConfig *config.AppConfig

	relayController *controller.RelayController

	isProduction bool
}

func NewRouter(i *do.Injector) (*Router, error) {
	appConfig := do.MustInvoke[*config.AppConfig](i)
	isProduction := appConfig.Env == "production"

	relayController := do.MustInvoke[*controller.RelayController](i)

	return &Router{
		appConfig:       appConfig,
		relayController: relayController,
		isProduction:    isProduction,
	}, nil
}

func (r *Router) InitializeRoutes(_ context.Context, engine *gin.Engine) {
	engine.GET("/health", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	apiGroup := engine.Group("/api")
	{
		apiV1Group := apiGroup.Group("/v1")
		{
			apiV1Group.POST("/relay", r.relayController.Relay)
			apiV1Group.POST("/relay/:id", r.relayController.GetRelayStatus)
		}
	}
}
