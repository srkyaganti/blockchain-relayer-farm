package boot

import (
	"context"
	"github.com/multisafe/blockchain-relayer-farm/internal/config"
	"github.com/multisafe/blockchain-relayer-farm/internal/router"
	"github.com/redis/go-redis/v9"
	"github.com/samber/do"
)

func Boot(ctx context.Context, i *do.Injector) {
	registerProviders(i)
}

func provideRedisClient(i *do.Injector) (*redis.Client, error) {
	appConfig := do.MustInvoke[*config.AppConfig](i)

	rdb := redis.NewClient(&redis.Options{
		Addr:     appConfig.Redis.Address,
		Password: "", // no password set
		DB:       0,  // use default DB
	})

	// check if the connection is successful
	err := rdb.Ping(context.Background()).Err()
	if err != nil {
		return nil, err
	}

	return rdb, nil
}

func registerProviders(i *do.Injector) {
	do.Provide(i, config.NewAppConfig)

	// redis
	do.Provide(i, provideRedisClient)

	// router
	do.Provide(i, router.NewRouter)
}
