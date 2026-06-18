package moon

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type ByDateCache interface {
	GetByDate(ctx context.Context, key string) (ByDateResponse, bool, error)
	SetByDate(ctx context.Context, key string, value ByDateResponse, ttl time.Duration) error
}

type RedisByDateCache struct {
	Client *redis.Client
}

func (c RedisByDateCache) GetByDate(ctx context.Context, key string) (ByDateResponse, bool, error) {
	if c.Client == nil {
		return ByDateResponse{}, false, nil
	}
	raw, err := c.Client.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return ByDateResponse{}, false, nil
	}
	if err != nil {
		return ByDateResponse{}, false, fmt.Errorf("get moon cache: %w", err)
	}
	var response ByDateResponse
	if err := json.Unmarshal(raw, &response); err != nil {
		return ByDateResponse{}, false, fmt.Errorf("decode moon cache: %w", err)
	}
	return response, true, nil
}

func (c RedisByDateCache) SetByDate(ctx context.Context, key string, value ByDateResponse, ttl time.Duration) error {
	if c.Client == nil || ttl <= 0 {
		return nil
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("encode moon cache: %w", err)
	}
	if err := c.Client.Set(ctx, key, raw, ttl).Err(); err != nil {
		return fmt.Errorf("set moon cache: %w", err)
	}
	return nil
}

func CacheKey(provider string, timezone string, date string) string {
	return fmt.Sprintf("moon:by-date:%s:%s:%s", provider, timezone, date)
}
