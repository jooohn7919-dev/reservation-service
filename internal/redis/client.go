package redis

import (
	"context"
	"log"

	goredis "github.com/redis/go-redis/v9"
)

func NewRedisClient(addr string) *goredis.Client {
	client := goredis.NewClient(
		&goredis.Options{
			Addr: addr,
		},
	)

	err := client.Ping(context.Background()).Err()

	if err != nil {
		log.Fatal("redis connect failed: %w", err)
	}

	log.Println("REDIS connected")
	return client
}
