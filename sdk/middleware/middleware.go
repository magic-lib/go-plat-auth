// Package middleware 提供 net/http 鉴权中间件：校验 Casdoor JWT，再按「用户 + 请求路径 + 方法」本地判定。
// 返回的 func(http.Handler) http.Handler 可直接用于 net/http、chi；go-zero 用 GoZero，gin 用 gin.WrapH 或自行适配。
package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/magic-lib/go-plat-auth/sdk/casdoorauth"
)

// TokenVerifier 校验令牌，*casdoorauth.Verifier 实现了它。
type TokenVerifier interface {
	Verify(token string) (*casdoorauth.Claims, error)
}

// Authorizer 做权限判定，*enforcer.Enforcer 实现了它。
type Authorizer interface {
	Enforce(sub string, obj string, act string) (bool, error)
}

// Options 是中间件配置。
type Options struct {
	Verifier   TokenVerifier
	Authorizer Authorizer
	// Skipper 返回 true 的请求不鉴权，例如健康检查。
	Skipper func(r *http.Request) bool
	// OnDenied 自定义拒绝时的响应；为空时返回 JSON {"code":状态码,"msg":原因}。
	OnDenied func(w http.ResponseWriter, r *http.Request, status int, err error)
}

// 拒绝原因，可用 errors.Is 判断。
var (
	ErrNoToken   = errors.New("missing bearer token")
	ErrForbidden = errors.New("permission denied")
)

type claimsKey struct{}

// ClaimsFromContext 取出中间件放入 context 的令牌信息。
func ClaimsFromContext(ctx context.Context) (*casdoorauth.Claims, bool) {
	c, ok := ctx.Value(claimsKey{}).(*casdoorauth.Claims)
	return c, ok
}

// New 创建中间件。未带令牌或令牌无效返回 401，无权限返回 403，判定出错返回 500。
func New(opts Options) (func(http.Handler) http.Handler, error) {
	if opts.Verifier == nil || opts.Authorizer == nil {
		return nil, errors.New("middleware: verifier and authorizer are required")
	}
	denied := opts.OnDenied
	if denied == nil {
		denied = writeDenied
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if opts.Skipper != nil && opts.Skipper(r) {
				next.ServeHTTP(w, r)
				return
			}

			token := bearerToken(r)
			if token == "" {
				denied(w, r, http.StatusUnauthorized, ErrNoToken)
				return
			}
			claims, err := opts.Verifier.Verify(token)
			if err != nil {
				denied(w, r, http.StatusUnauthorized, err)
				return
			}

			ok, err := opts.Authorizer.Enforce(claims.UserID(), r.URL.Path, r.Method)
			if err != nil {
				denied(w, r, http.StatusInternalServerError, err)
				return
			}
			if !ok {
				denied(w, r, http.StatusForbidden, ErrForbidden)
				return
			}

			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), claimsKey{}, claims)))
		})
	}, nil
}

// GoZero 把 New 的结果转成 go-zero 的中间件签名 func(http.HandlerFunc) http.HandlerFunc。
func GoZero(mw func(http.Handler) http.Handler) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return mw(next).ServeHTTP
	}
}

func bearerToken(r *http.Request) string {
	h := r.Header.Get("Authorization")
	const prefix = "bearer "
	if len(h) > len(prefix) && strings.EqualFold(h[:len(prefix)], prefix) {
		return strings.TrimSpace(h[len(prefix):])
	}
	return ""
}

func writeDenied(w http.ResponseWriter, _ *http.Request, status int, err error) {
	msg := http.StatusText(status)
	switch {
	case errors.Is(err, ErrNoToken), errors.Is(err, ErrForbidden):
		msg = err.Error()
	case status == http.StatusUnauthorized:
		msg = "invalid token"
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"code": status, "msg": msg})
}
