package notify

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

// SubscribeOptions 是订阅的配置。
type SubscribeOptions struct {
	Channel      string      // 默认 DefaultChannel
	Organization string      // 只处理该组织的变更；为空则全部处理。组织未知的消息总会处理
	OnError      func(error) // 消息解析失败、订阅意外结束时回调
}

// Start 订阅变更频道，收到相关消息时调用 onChange（通常是 enforcer.Notify）。
// 订阅建立失败时直接返回错误；成功后在后台运行，ctx 结束时退出。
func Start(ctx context.Context, sub Subscriber, opts SubscribeOptions, onChange func(Message)) error {
	if sub == nil || onChange == nil {
		return errors.New("notify: subscriber and onChange are required")
	}
	if opts.Channel == "" {
		opts.Channel = DefaultChannel
	}
	msgs, err := sub.Subscribe(ctx, opts.Channel)
	if err != nil {
		return fmt.Errorf("notify: subscribe %s: %w", opts.Channel, err)
	}

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case payload, ok := <-msgs:
				if !ok {
					if ctx.Err() == nil && opts.OnError != nil {
						opts.OnError(fmt.Errorf("notify: subscription to %s closed", opts.Channel))
					}
					return
				}
				var m Message
				if err := json.Unmarshal(payload, &m); err != nil {
					if opts.OnError != nil {
						opts.OnError(fmt.Errorf("notify: decode message: %w", err))
					}
					continue
				}
				if opts.Organization != "" && m.Organization != "" && m.Organization != opts.Organization {
					continue
				}
				onChange(m)
			}
		}
	}()
	return nil
}
