package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/benderrr/digimart/internal/domain"
	"github.com/redis/go-redis/v9"
)

type ProductCache struct {
	redis  *redis.Client
	ttl    time.Duration
	prefix string
}

func NewProductCache(redis *redis.Client, ttl time.Duration) *ProductCache {
	return &ProductCache{
		redis:  redis,
		ttl:    ttl,
		prefix: "product:",
	}
}

func (c *ProductCache) Get(ctx context.Context, id int64) (*domain.Product, error) {
	key := fmt.Sprintf("%s%d", c.prefix, id)

	data, err := c.redis.Get(ctx, key).Result()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get from cache: %w", err)
	}

	var product domain.Product
	if err := json.Unmarshal([]byte(data), &product); err != nil {
		return nil, fmt.Errorf("failed to unmarshal product: %w", err)
	}

	return &product, nil
}

func (c *ProductCache) Set(ctx context.Context, product *domain.Product) error {
	key := fmt.Sprintf("%s%d", c.prefix, product.ID)

	data, err := json.Marshal(product)
	if err != nil {
		return fmt.Errorf("failed to marshal product: %w", err)
	}

	if err := c.redis.Set(ctx, key, data, c.ttl).Err(); err != nil {
		return fmt.Errorf("failed to set cache: %w", err)
	}

	return nil
}

func (c *ProductCache) Delete(ctx context.Context, id int64) error {
	key := fmt.Sprintf("%s%d", c.prefix, id)

	if err := c.redis.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("failed to delete from cache: %w", err)
	}

	return nil
}
