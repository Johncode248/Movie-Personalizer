package redisdb

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

type Client struct {
	*redis.Client
}

var RedisModule *Client

func Connect(ctx context.Context, addr, password string, db int) (*Client, error) {
	rdb := redis.NewClient(&redis.Options{Addr: addr, Password: password, DB: db})
	if err := rdb.Ping(ctx).Err(); err != nil {
		rdb.Close()
		return nil, fmt.Errorf("ping redis: %w", err)
	}

	RedisModule = &Client{rdb}

	return &Client{Client: rdb}, nil
}

func (c *Client) Check(ctx context.Context) error {
	return c.Client.Ping(ctx).Err()
}
