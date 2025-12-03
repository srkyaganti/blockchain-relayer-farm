package main

import (
	"context"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/multisafe/blockchain-relayer-farm/internal/boot"
	"github.com/multisafe/blockchain-relayer-farm/internal/router"
	"github.com/multisafe/blockchain-relayer-farm/internal/service"
	"github.com/samber/do"
)

func main() {
	i := do.New()
	ctx := context.Background()

	boot.Boot(ctx, i)

	ginEngine := gin.Default()

	routerInstance := do.MustInvoke[*router.Router](i)
	routerInstance.InitializeRoutes(ctx, ginEngine)

	_, err := service.NewFundingService(i)
	if err != nil {
		log.Fatalf("error creating funding service: %v", err)
	}

	err = ginEngine.Run(":8080")
	if err != nil {
		log.Fatalf("error starting gin server: %v", err)
	}
	log.Printf("server started on port 8080")
}
