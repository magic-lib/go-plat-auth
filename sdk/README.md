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
| `notify` | 权限变更通知：`NewWebhookHandler` 接收 Casdoor Webhook 并发布到 Redis，`Start` 订阅后回调（通常是 `enf.Notify`） |
| `menu` | 按人或角色过滤菜单树：授权父菜单即授权子树，只授权子菜单时父菜单作为容器显示，拒绝优先；同时返回有权限的编码（用于按钮） |
| `notify/redisv8`、`notify/redisv9` | 把 go-redis v8 / v9 客户端适配为 `notify.Publisher`、`notify.Subscriber` |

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

## 权限变更通知

```
Casdoor 改角色/权限 ──Webhook──▶ 中转（NewWebhookHandler）──Redis 发布──▶ 各业务服务（notify.Start）──▶ enf.Notify() 立即重载
```

中转部署在任意一个内网服务里（只需一个）：

```go
relay, err := notify.NewWebhookHandler(notify.WebhookOptions{
	Publisher: redisv9.New(rdb),     // go-redis v8 用 redisv8.New(rdb)
	Token:     cfg.WebhookToken,     // 共享密钥，与 Casdoor Webhook 的 X-Webhook-Token 头一致
	OnError:   func(err error) { logx.Errorf("webhook relay: %v", err) },
})
if err != nil {
	return fmt.Errorf("new webhook relay: %w", err)
}
mux.Handle("/casdoor/webhook", relay)
```

各业务服务订阅：

```go
err := notify.Start(ctx, redisv9.New(rdb), notify.SubscribeOptions{
	Organization: "zamloan", // 只处理本组织的变更
	OnError:      func(err error) { logx.Errorf("policy notify: %v", err) },
}, func(notify.Message) { enf.Notify() })
if err != nil {
	return fmt.Errorf("subscribe policy changes: %w", err)
}
```

Casdoor 中的 Webhook 配置：
- **挂在 `built-in` 组织下**：非 built-in 组织的 Webhook 只能访问公网地址，发不到内网中转。挂在 built-in 下会收到所有组织的事件，中转按被修改对象的 owner 填 `organization`，订阅方按组织过滤。
- URL 填中转地址，Method `POST`，Content-Type `application/json`；Headers 加 `X-Webhook-Token: <共享密钥>`。
- Events 勾选 `notify.DefaultActions` 中的事件（角色、权限、用户、分组、模型的增删改和批量上传）。

行为说明：
- 执行失败的请求、无关事件会被中转跳过（返回 204）；密钥不对返回 401；发布 Redis 失败返回 502，由 Casdoor 重试。
- Casdoor 每 30 秒轮询投递一次 Webhook，所以改动后一般 30 秒内生效（本机实测 12.5 秒、29.9 秒）。
- Redis Pub/Sub 不保证送达（服务重启、断线期间的消息会丢），enforcer 每 60 秒的版本核对是兜底。

判定时 subject 是用户 ID（`组织/用户名`）或角色 ID（`role:组织/角色名`，导出时加前缀，避免与同名用户混淆），object 是请求路径，action 是 HTTP 方法。
自己调用判定时用 `enf.EnforceSubject(enforcer.Subject{Organization: "zamloan", Name: "alice"}, obj, act)`，
按角色判定加 `Kind: enforcer.KindRole`；组织和名称分开传入，由 SDK 拼接并校验（为空、带 `/`、首尾空格、类型未知返回 `enforcer.ErrInvalidSubject`）；
按多个角色判定用 `enf.EnforceAny`。
多环境时 `client.Config` 和 `Subject` 都填 `Env`（如 `test`、`pro`，原样使用），实际组织为 `组织-环境`；
`Subject` 的实际组织与已加载策略不一致时返回 `enforcer.ErrOrganizationMismatch`。
组织使用其他组织的账号（账号共享，管理端申请并审批通过）时，导出策略会带上用户可以来自的组织（`userOrganizations`），`EnforceSubject` 按顺序查找用户，不用配置：混用模式（默认）本组织优先，独占模式只查登录组织；没有共享时用本组织的用户。
权限里的资源可以用 keyMatch2 通配，例如 `/api/credit/*`、`/api/order/:id`。

## 菜单过滤

```go
res, err := menu.Filter(menuEnf, []enforcer.Subject{{Organization: "zamloan", Name: "alice"}}, tree, menu.Options{})
// res.Tree 可见的菜单树（Granted=false 表示只是容器），res.Codes 有权限的编码
```

启动时调用 `menu.Register(ctx, cli, domain, tree)` 把菜单树登记到 Casdoor，权限页资源类型选「菜单」即可下拉选择编码。

启动时调用 `api.Register(ctx, cli, domain, module, items)` 把要单独授权的接口登记到 Casdoor（模块必填，登记哪些由开发决定，可用 `api.Select` 从路由表按条件挑选），权限页资源类型选「接口」即可下拉选择。
登记只替换本系统上次登记的；管理员在「菜单资源」页手工添加的编码保留，同名时以手工的为准。
菜单用单独的域和 `rbac-dom-code` 模型，动作默认 `view`。需要区分「明确拒绝」和「没有配置」时，
可直接用 `enf.DecideSubject` 返回的 `enforcer.DecisionAllow` / `DecisionDeny` / `DecisionNone`。详见仓库根目录 README「菜单权限」一节。

## 检查

```bash
make sdk-check   # 在仓库根目录：gofmt、vet、build、test（GOWORK=off）
```
