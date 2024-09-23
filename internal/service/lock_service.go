package service

import (
	"context"
	"github.com/redis/go-redis/v9"
	"github.com/samber/do"
	"time"
)

type LockService struct {
	rdb *redis.Client
}

func NewLockService(i *do.Injector) (*LockService, error) {
	rdb := do.MustInvoke[*redis.Client](i)

	return &LockService{
		rdb: rdb,
	}, nil
}

func (s *LockService) AcquireLock(ctx context.Context, key string, expiration time.Duration) (bool, error) {
	return s.rdb.SetNX(ctx, key, "1", expiration).Result()
}

func (s *LockService) ReleaseLock(ctx context.Context, key string) error {
	return s.rdb.Del(ctx, key).Err()
}
