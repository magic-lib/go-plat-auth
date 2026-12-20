package redisv8

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/go-redis/redis/v8"
)

// 需要真实 Redis：设置环境变量 GO_PLAT_AUTH_TEST_REDIS=127.0.0.1:6379 后运行，否则跳过。
func TestPublishSubscribe(t *testing.T) {
	addr := os.Getenv("GO_PLAT_AUTH_TEST_REDIS")
	if addr == "" {
		t.Skip("GO_PLAT_AUTH_TEST_REDIS not set")
	}
	rdb := redis.NewUniversalClient(&redis.UniversalOptions{Addrs: []string{addr}})
	defer func() { _ = rdb.Close() }()
	c := New(rdb)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	ch := "go-plat-auth:test:redisv8"
	msgs, err := c.Subscribe(ctx, ch)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Publish(ctx, ch, []byte("hello")); err != nil {
		t.Fatal(err)
	}
	select {
	case m := <-msgs:
		if string(m) != "hello" {
			t.Fatalf("got %q", m)
		}
	case <-ctx.Done():
		t.Fatal("message not received")
	}

	cancel()
	select {
	case _, ok := <-msgs:
		if ok {
			t.Fatal("channel should be closed after cancel")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("channel not closed after cancel")
	}
}
