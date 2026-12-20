// Package notify 传递权限变更通知：Casdoor Webhook → 中转（WebhookHandler）→ Redis 发布 →
// 各业务服务订阅（Start）→ 调用 enforcer.Notify 立即重新加载策略。
// Redis Pub/Sub 不保证送达，enforcer 的定期版本核对是兜底。
package notify

import (
	"context"
)

// DefaultChannel 是默认的 Redis 频道。
const DefaultChannel = "go-plat-auth:policy-changed"

// DefaultActions 是会影响判定结果的 Casdoor 接口（Webhook 事件名）。
var DefaultActions = []string{
	"add-role", "update-role", "delete-role", "upload-roles",
	"add-permission", "update-permission", "update-permissions", "delete-permission", "upload-permissions",
	"add-user", "update-user", "delete-user", "upload-users", "sync-ldap-users",
	"add-group", "update-group", "delete-group", "upload-groups", "remove-user-from-group",
	"add-model", "update-model", "delete-model",
}

// Message 是发布到 Redis 的变更消息。
type Message struct {
	Organization string `json:"organization"` // 被修改对象所属组织；取不到时为空，订阅方按「可能相关」处理
	Action       string `json:"action"`       // Casdoor 接口名，例如 update-role
	Name         string `json:"name"`         // 被修改对象名，取不到时为空
	Time         string `json:"time"`         // 中转收到的时间，RFC3339
}

// Publisher 发布消息，redisv8.New / redisv9.New 返回的客户端实现了它。
type Publisher interface {
	Publish(ctx context.Context, channel string, payload []byte) error
}

// Subscriber 订阅频道，返回的通道在 ctx 结束或订阅关闭时关闭。
type Subscriber interface {
	Subscribe(ctx context.Context, channel string) (<-chan []byte, error)
}
