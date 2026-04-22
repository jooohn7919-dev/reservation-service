package redis

import (
	"context"
	"fmt"
	"strconv"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

type StockCache struct {
	client *goredis.Client
}

func NewStockCache(
	client *goredis.Client,
) *StockCache {

	return &StockCache{
		client: client,
	}
}

// сохранить available
func (c *StockCache) SetAvailable(
	ctx context.Context,
	productID string,
	available int,
) error {

	key := fmt.Sprintf(
		"stock:available:%s",
		productID,
	)

	return c.client.Set(
		ctx,
		key,
		available,
		10*time.Minute,
	).Err()
}

// получить available
func (c *StockCache) GetAvailable(
	ctx context.Context,
	productID string,
) (int, error) {

	key := fmt.Sprintf(
		"stock:available:%s",
		productID,
	)

	val, err := c.client.Get(
		ctx,
		key,
	).Result()

	if err != nil {
		return 0, err
	}

	return strconv.Atoi(val)
}
