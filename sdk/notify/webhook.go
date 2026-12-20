package notify

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// TokenHeader 是 Webhook 携带共享密钥的请求头，在 Casdoor Webhook 的 Headers 中配置同名头。
const TokenHeader = "X-Webhook-Token"

// WebhookOptions 是 Webhook 中转的配置。
type WebhookOptions struct {
	Publisher Publisher
	Token     string        // 共享密钥，必填；与 Casdoor Webhook 中 X-Webhook-Token 的值一致
	Channel   string        // 默认 DefaultChannel
	Actions   []string      // 需要转发的事件，默认 DefaultActions
	OnError   func(error)   // 发布失败等错误回调，用于记录日志
	Timeout   time.Duration // 单次发布超时，默认 3 秒
}

// casdoorRecord 是 Casdoor Webhook 推送的记录中用到的字段。
type casdoorRecord struct {
	Organization string `json:"organization"` // 操作人所在组织，不一定是被修改对象的组织
	Action       string `json:"action"`
	Object       string `json:"object"`   // 请求体 JSON
	Response     string `json:"response"` // 形如 {status:"ok", msg:""}，不是合法 JSON
}

// NewWebhookHandler 创建接收 Casdoor Webhook 的 http.Handler：校验密钥，跳过无关事件和执行失败的请求，
// 把变更消息发布到 Redis。Casdoor 只要求返回 2xx；发布失败返回 502，Casdoor 会按其重试策略重发。
func NewWebhookHandler(opts WebhookOptions) (http.Handler, error) {
	if opts.Publisher == nil {
		return nil, errors.New("notify: publisher is required")
	}
	if opts.Token == "" {
		return nil, errors.New("notify: webhook token is required")
	}
	if opts.Channel == "" {
		opts.Channel = DefaultChannel
	}
	if len(opts.Actions) == 0 {
		opts.Actions = DefaultActions
	}
	if opts.Timeout <= 0 {
		opts.Timeout = 3 * time.Second
	}
	actions := make(map[string]struct{}, len(opts.Actions))
	for _, a := range opts.Actions {
		actions[a] = struct{}{}
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		if subtle.ConstantTimeCompare([]byte(r.Header.Get(TokenHeader)), []byte(opts.Token)) != 1 {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		body, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var rec casdoorRecord
		if err := json.Unmarshal(body, &rec); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		if _, ok := actions[rec.Action]; !ok || isFailedResponse(rec.Response) {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		msg := Message{Action: rec.Action, Time: time.Now().Format(time.RFC3339)}
		msg.Organization, msg.Name = objectOwnerAndName(rec.Object)
		payload, err := json.Marshal(msg)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), opts.Timeout)
		defer cancel()
		if err := opts.Publisher.Publish(ctx, opts.Channel, payload); err != nil {
			if opts.OnError != nil {
				opts.OnError(fmt.Errorf("notify: publish %s: %w", rec.Action, err))
			}
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}), nil
}

// isFailedResponse 判断 Casdoor 记录的响应是否为失败；失败的请求也会触发 Webhook。
func isFailedResponse(resp string) bool {
	compact := strings.ReplaceAll(resp, " ", "")
	return strings.Contains(compact, `status:"error"`) || strings.Contains(compact, `"status":"error"`)
}

// objectOwnerAndName 从请求体中取被修改对象的 owner 和 name；批量上传等取不到时返回空。
func objectOwnerAndName(object string) (string, string) {
	var o struct {
		Owner string `json:"owner"`
		Name  string `json:"name"`
	}
	if object == "" || json.Unmarshal([]byte(object), &o) != nil {
		return "", ""
	}
	return o.Owner, o.Name
}
