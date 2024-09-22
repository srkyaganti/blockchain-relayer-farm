package main

import (
	"context"
	"github.com/gin-gonic/gin"
	"github.com/multisafe/blockchain-relayer-farm/internal/boot"
	"github.com/multisafe/blockchain-relayer-farm/internal/router"
	"github.com/samber/do"
	"log"
)

func main() {
	i := do.New()
	ctx := context.Background()

	boot.Boot(ctx, i)

	ginEngine := gin.Default()

	routerInstance := do.MustInvoke[*router.Router](i)
	routerInstance.InitializeRoutes(ctx, ginEngine)

	err := ginEngine.Run(":8080")
	if err != nil {
		log.Fatalf("error starting gin server: %v", err)
	}
	log.Printf("server started on port 8080")
}
