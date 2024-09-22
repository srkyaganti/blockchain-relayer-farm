package boot

import (
	"context"
	"github.com/multisafe/blockchain-relayer-farm/internal/config"
	"github.com/multisafe/blockchain-relayer-farm/internal/router"
	"github.com/samber/do"
)

func Boot(ctx context.Context, i *do.Injector) {
	registerProviders(i)
}

func registerProviders(i *do.Injector) {
	do.Provide(i, config.NewAppConfig)

	// router
	do.Provide(i, router.NewRouter)
}
