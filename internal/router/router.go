package router

import (
	"context"
	"github.com/gin-gonic/gin"
	"github.com/multisafe/blockchain-relayer-farm/internal/config"
	"github.com/samber/do"
	"net/http"
)

type Router struct {
	appConfig *config.AppConfig

	isProduction bool
}

func NewRouter(i *do.Injector) (*Router, error) {
	appConfig := do.MustInvoke[*config.AppConfig](i)
	isProduction := appConfig.Env == "production"

	return &Router{
		appConfig:    appConfig,
		isProduction: isProduction,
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
			apiV1Group.GET("/alive", func(c *gin.Context) {
				c.Status(http.StatusOK)
			})
		}
	}
}
