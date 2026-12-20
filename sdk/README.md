# go-plat-auth/sdk

业务服务引入的鉴权 SDK：本地校验 Casdoor 签发的 JWT，从 Casdoor 拉取本系统（域）的策略在内存中判定。

```bash
go get github.com/magic-lib/go-plat-auth/sdk
```

| 包 | 作用 |
|---|---|
| `client` | 调用 Casdoor 策略导出接口 `GET /api/get-permission-policies`（应用 ClientId/ClientSecret，Basic Auth） |
| `enforcer` | 本地判定：加载策略，按版本号定期核对（默认 60 秒），`Notify()` 触发立即重新加载；加载失败沿用旧策略，从未加载成功则拒绝 |
| `casdoorauth` | 用 Casdoor 证书校验 access token：签名、过期时间、iss、aud、令牌类型 |
| `middleware` | net/http 中间件：401 未登录或令牌无效，403 无权限，500 判定出错；`GoZero()` 转成 go-zero 中间件 |

## 用法

```go
c, err := client.New(client.Config{
	Endpoint:     "http://casdoor:8000",
	ClientID:     cfg.ClientID,     // 本系统在 Casdoor 中的应用
	ClientSecret: cfg.ClientSecret, // 从配置或密钥服务读取，不要写在代码里
	Organization: "zamloan",
})
if err != nil {
	return fmt.Errorf("new casdoor client: %w", err)
}

enf, err := enforcer.New(c, enforcer.Config{
	Domain:  "credit", // 本系统的域
	OnError: func(err error) { logx.Errorf("reload policies: %v", err) },
})
if err != nil {
	return fmt.Errorf("new enforcer: %w", err)
}
if err := enf.Load(ctx); err != nil { // 启动时先同步加载一次
	return fmt.Errorf("load policies: %w", err)
}
enf.Start(ctx) // 后台定期核对；收到权限变更消息时调用 enf.Notify()

v, err := casdoorauth.NewVerifier(casdoorauth.Config{
	CertificatePEM: certPEM,      // Casdoor 中该应用使用的证书
	Audience:       cfg.ClientID, // 只接受签给本系统的令牌
})
if err != nil {
	return fmt.Errorf("new verifier: %w", err)
}

mw, err := middleware.New(middleware.Options{
	Verifier:   v,
	Authorizer: enf,
	Skipper:    func(r *http.Request) bool { return r.URL.Path == "/health" },
})
if err != nil {
	return fmt.Errorf("new auth middleware: %w", err)
}

// net/http、chi：mw(handler)
// go-zero：server.Use(middleware.GoZero(mw))
// 业务代码取当前用户：claims, ok := middleware.ClaimsFromContext(r.Context())
```

判定时 subject 是 Casdoor 用户 ID（`组织/用户名`），object 是请求路径，action 是 HTTP 方法；
权限里的资源可以用 keyMatch2 通配，例如 `/api/credit/*`、`/api/order/:id`。

## 检查

```bash
make sdk-check   # 在仓库根目录：gofmt、vet、build、test（GOWORK=off）
```
