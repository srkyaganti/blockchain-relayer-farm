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

// ReleaseMultipleLocks releases locks for multiple keys
func (s *LockService) ReleaseMultipleLocks(ctx context.Context, keys []string) error {
	return s.rdb.Del(ctx, keys...).Err()
}

func (s *LockService) GetAvailableLocks(ctx context.Context, keys *[]string) (*[]string, error) {
	values, err := s.rdb.MGet(ctx, *keys...).Result()
	if err != nil {
		return nil, err
	}

	results := make([]string, 0)
	for i, key := range *keys {
		if values[i] != nil {
			results = append(results, key)
		}
	}

	return &results, nil
}

// SetMultipleKeys sets values for multiple keys
func (s *LockService) SetMultipleKeys(ctx context.Context, keyValues map[string]interface{}, expiration time.Duration) error {
	pipe := s.rdb.Pipeline()

	for key, value := range keyValues {
		pipe.Set(ctx, key, value, expiration)
	}

	_, err := pipe.Exec(ctx)
	return err
}
