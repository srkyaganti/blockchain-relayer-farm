package boot

import (
	"context"
	"fmt"
	"github.com/multisafe/blockchain-relayer-farm/internal/accessor"
	"github.com/multisafe/blockchain-relayer-farm/internal/config"
	"github.com/multisafe/blockchain-relayer-farm/internal/controller"
	"github.com/multisafe/blockchain-relayer-farm/internal/repository"
	"github.com/multisafe/blockchain-relayer-farm/internal/router"
	"github.com/multisafe/blockchain-relayer-farm/internal/service"
	"github.com/redis/go-redis/v9"
	"github.com/samber/do"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"log"
)

func Boot(ctx context.Context, i *do.Injector) {
	registerProviders(i)
}

func provideRedisClient(i *do.Injector) (*redis.Client, error) {
	appConfig := do.MustInvoke[*config.AppConfig](i)

	address := fmt.Sprintf("%s:%d", appConfig.Redis.Host, appConfig.Redis.Port)

	rdb := redis.NewClient(&redis.Options{
		Addr:     address,
		Password: appConfig.Redis.Password,
		DB:       appConfig.Redis.Db,
	})

	// check if the connection is successful
	err := rdb.Ping(context.Background()).Err()
	if err != nil {
		return nil, err
	}

	return rdb, nil
}

func provideSqlSession(i *do.Injector) (*gorm.DB, error) {
	appConfig := do.MustInvoke[*config.AppConfig](i)

	username := appConfig.Database.Username
	password := appConfig.Database.Password
	host := appConfig.Database.Host
	port := appConfig.Database.Port
	database := appConfig.Database.Database

	connectionUrl := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true", username, password, host, port, database)

	db, err := gorm.Open(mysql.Open(connectionUrl), &gorm.Config{})

	if err != nil {
		log.Fatal("Error connecting to the database: ", err)
	}

	return db, nil
}

func registerProviders(i *do.Injector) {
	do.Provide(i, config.NewAppConfig)

	// database
	do.Provide(i, provideSqlSession)

	// redis
	do.Provide(i, provideRedisClient)

	// accessors
	do.Provide(i, accessor.NewBlockchainAccessor)

	// repositories
	do.Provide(i, repository.NewRelayRequestRepository)
	do.Provide(i, repository.NewRelayAttemptRepository)

	// services
	do.Provide(i, service.NewLockService)
	do.Provide(i, service.NewAccountService)
	do.Provide(i, service.NewGasPriceService)
	do.Provide(i, service.NewRelayerService)
	do.Provide(i, service.NewRelayRequestManagerService)
	do.Provide(i, service.NewErc20Service)
	do.Provide(i, service.NewFundingService)

	// controllers
	do.Provide(i, controller.NewRelayController)

	// router
	do.Provide(i, router.NewRouter)
}
