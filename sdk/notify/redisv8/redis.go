// Package redisv8 把 go-redis v8 客户端适配为 notify.Publisher 和 notify.Subscriber。
package redisv8

import (
	"context"
	"fmt"

	"github.com/go-redis/redis/v8"
	"github.com/magic-lib/go-plat-auth/sdk/notify"
)

// Client 包装 redis.UniversalClient。
type Client struct {
	rdb redis.UniversalClient
}

var (
	_ notify.Publisher  = (*Client)(nil)
	_ notify.Subscriber = (*Client)(nil)
)

// New 创建适配器。
func New(rdb redis.UniversalClient) *Client {
	return &Client{rdb: rdb}
}

// Publish 发布消息。
func (c *Client) Publish(ctx context.Context, channel string, payload []byte) error {
	if err := c.rdb.Publish(ctx, channel, payload).Err(); err != nil {
		return fmt.Errorf("redis publish: %w", err)
	}
	return nil
}

// Subscribe 订阅频道；连接断开时 go-redis 会自动重连并重新订阅。ctx 结束时关闭订阅和返回的通道。
func (c *Client) Subscribe(ctx context.Context, channel string) (<-chan []byte, error) {
	ps := c.rdb.Subscribe(ctx, channel)
	if _, err := ps.Receive(ctx); err != nil {
		_ = ps.Close()
		return nil, fmt.Errorf("redis subscribe: %w", err)
	}

	out := make(chan []byte, 16)
	go func() {
		defer close(out)
		defer func() { _ = ps.Close() }()
		msgs := ps.Channel()
		for {
			select {
			case <-ctx.Done():
				return
			case m, ok := <-msgs:
				if !ok {
					return
				}
				select {
				case out <- []byte(m.Payload):
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return out, nil
}
