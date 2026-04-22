package persistent

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/ducnpdev/godev-kit/services/product/internal/entity"
	"github.com/go-redis/redis/v8"
)

// ProductRedisCache implements repo.ProductCacheRepo using Redis.
type ProductRedisCache struct {
	client *redis.Client
}

func NewProductRedisCache(client *redis.Client) *ProductRedisCache {
	return &ProductRedisCache{client: client}
}

func (c *ProductRedisCache) Get(ctx context.Context, productID int64) (*entity.Product, error) {
	key := fmt.Sprintf("product:%d", productID)
	data, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		return nil, err
	}

	var product entity.Product
	if err := json.Unmarshal(data, &product); err != nil {
		return nil, err
	}
	return &product, nil
}

func (c *ProductRedisCache) Set(ctx context.Context, product *entity.Product, ttl time.Duration) error {
	key := fmt.Sprintf("product:%d", product.ID)
	data, err := json.Marshal(product)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, key, data, ttl).Err()
}

func (c *ProductRedisCache) Invalidate(ctx context.Context, productID int64) error {
	key := fmt.Sprintf("product:%d", productID)
	return c.client.Del(ctx, key).Err()
}

func (c *ProductRedisCache) InvalidateList(ctx context.Context) error {
	iter := c.client.Scan(ctx, 0, "products:list:*", 100).Iterator()
	for iter.Next(ctx) {
		c.client.Del(ctx, iter.Val())
	}
	return iter.Err()
}
