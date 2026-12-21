# go-plat-auth

统一登录与权限鉴定：一个 Casdoor 服务为多个业务系统提供登录和角色权限管理，各系统引入 `sdk/` 在本地校验令牌、判定接口权限。

```
            ┌──────────── 管理端（Casdoor 界面）────────────┐
            │ 组织 / 应用(=业务系统) / 用户 / 角色 / 权限      │
            └───────────────┬───────────────┬───────────────┘
            登录、签发 JWT   │               │ 改权限 → Webhook
                            ▼               ▼
  浏览器 ──Bearer JWT──▶ 业务系统(sdk) ◀─Redis─ 中转(sdk/notify)
                         │ 1. 本地验签 JWT
                         │ 2. 内存中按「用户 + 路径 + 方法」判定
                         └ 3. 启动拉策略，收到通知或每 60 秒核对版本后重载
```

| 目录 | 说明 |
|---|---|
| `casdoor/` | Casdoor 源码（git subtree 导入，独立 go.mod），负责统一登录、用户与角色权限管理界面，构建为独立镜像。新增了策略导出接口，改动见 `docs/casdoor-changes.md` |
| `sdk/` | Go SDK（独立 go.mod，`github.com/magic-lib/go-plat-auth/sdk`）：JWT 校验、策略加载与本地判定、HTTP 中间件、权限变更通知，详见 `sdk/README.md` |
| `deploy/init_data.json` | Casdoor 启动时自动初始化的组织、导航栏项和通用模型 |
| `deploy/p0/` | 本机验证用的 docker compose（Casdoor + MySQL） |
| `docs/` | 开发方案、P0 验证结论、对 Casdoor 的改动记录 |

---

## 一、部署 Casdoor

### 1. 构建镜像

```bash
make casdoor-image                                   # 默认 linux/amd64，镜像 go-plat-auth/casdoor:dev
make casdoor-image TAG=v1.0.2026122001               # 指定标签
make casdoor-image PLATFORM=linux/arm64 TAG=dev      # 本机 M 系列芯片运行用
```

首次构建约 5 分钟（下载 Node 与 Go 依赖），之后有缓存很快；镜像约 180MB。推送到镜像仓库后在服务器上运行。

不用 Makefile 也可以在任何 Docker 23+ 环境中直接构建（Dockerfile 使用 BuildKit 语法；需要能访问 Docker Hub、npm 和 Go 模块代理）：

```bash
docker build --target STANDARD --build-arg VERSION=v1.0.2026122001 -t <镜像仓库>/go-plat-auth/casdoor:v1.0.2026122001 casdoor
docker push <镜像仓库>/go-plat-auth/casdoor:v1.0.2026122001
```

`--target STANDARD` 只含 Casdoor；`ALLINONE` 内置数据库，仅供演示。不传 `VERSION` 时版本号显示为 `dev`。

**GitLab 自动构建**：仓库根目录的 `.gitlab-ci.yml` 与 credit-server 的结构一致（runner 挂载宿主机 Docker，推送到 GitLab 镜像仓库）：

| 触发 | 镜像 |
|---|---|
| 打 tag（如 `v1.0.2026122001`） | `$CI_REGISTRY_IMAGE/casdoor:<tag>`，版本号为 tag 名 |
| `dev` 分支 | `localhost:5000/<项目路径>/casdoor:dev`（`dev-runner`） |
| 其他分支 | `$CI_REGISTRY_IMAGE/casdoor:<分支名>`，版本号为提交短哈希 |

分支只在 `casdoor/` 或 `.gitlab-ci.yml` 有改动时构建，只改 `sdk/`、`docs/` 不触发；打 tag 总是构建。
仓库需要在公司 GitLab 上（或从 GitHub 镜像同步过去）才会运行流水线，不需要额外配置 CI 变量。

### 2. 准备数据库

Casdoor 需要一个独立的 MySQL 库（默认库名 `casdoor`）。首次启动加 `--createDatabase=true` 会自动建库建表；
也可以由 DBA 先建好空库，再用只有该库权限的账号连接。

### 3. 配置与运行

**配置怎么读**：镜像工作目录是 `/`，配置文件在容器内的 `/conf/app.conf`，容器以 uid 1000 运行。每个配置项按以下顺序取值：

1. 同名环境变量，例如 `dataSourceName`；
2. `<配置名>_FILE` 环境变量指向的文件内容（适合放密码，例如 `dataSourceName_FILE=/run/secrets/dsn`）；
3. `/conf/app.conf` 里的值。

例外：`runmode`、`copyrequestbody` 等 **Beego 框架自身的设置只从 `app.conf` 读**（环境变量只能覆盖 `httpport`、`appname`）。
例如只设环境变量 `runmode=prod` 时，Casdoor 自己的逻辑按 prod 处理，但框架仍是镜像自带 `app.conf` 里的 `dev`，会开放 `/swagger` 接口文档。
所以正式部署要**挂载完整的 `app.conf`**。不要用 `BEEGO_RUNMODE` 环境变量，它会让框架改读 `conf/prod.app.conf`。

主要配置项：

| 配置 | 说明 |
|---|---|
| `runmode` | `prod`（只能在 `app.conf` 里改） |
| `driverName` | `mysql` |
| `dataSourceName` | `用户:密码@tcp(主机:3306)/`（结尾的 `/` 不能少，库名单独配置）；建议用只有 casdoor 库权限的账号 |
| `dbName` | 库名，例如 `casdoor` |
| `origin` | **Casdoor 对外访问地址**，例如 `https://auth.example.com`。决定 JWT 中的 `iss`、OAuth 回调和发现文档地址，必须配置且与浏览器访问的地址一致 |
| `initAdminPassword` | 首次建库时 `built-in/admin` 的初始密码；不设置则为默认弱密码，必须设置随机密码并在首次登录后修改 |
| `initDataFile`、`initDataMerge` | 启动时导入 `deploy/init_data.json`（预置模型和菜单设置），合并模式只补充和覆盖文件里写到的内容 |
| `redisEndpoint` | 多副本部署时填写，共享登录会话 |
| `socks5Proxy` | 上游默认 `127.0.0.1:10808`，服务器没有代理时置空 |
| `httpport` | 监听端口，默认 8000 |

**正式部署：挂载完整的 app.conf**

`deploy/prod/` 下是正式部署用的文件：

| 文件 | 说明 |
|---|---|
| `docker-compose.yml` | 只有 Casdoor，连接已有的 MySQL；挂载 `app.conf`、`init_data.json` 和日志目录 |
| `app.conf.example` | 配置模板：基于 `casdoor/conf/app.conf`，已改好 `runmode = prod`、关闭代理、日志保留 30 天、启用 `init_data.json`；带 `<>` 的项要填 |

```bash
cd deploy/prod
cp app.conf.example app.conf          # 填 dataSourceName、origin、initAdminPassword；app.conf 已被 git 忽略，不要提交
chmod 600 app.conf
mkdir -p logs && sudo chown 1000 logs # 容器以 uid 1000 写日志
echo 'CASDOOR_IMAGE=<镜像仓库>/go-plat-auth/casdoor:v1.0.2026122101' > .env
docker compose up -d
docker compose ps                     # 状态为 healthy 即启动完成（镜像自带 /api/health 健康检查）
```

`docker-compose.yml` 的核心部分：

```yaml
services:
  casdoor:
    image: ${CASDOOR_IMAGE:?请在 .env 中设置 CASDOOR_IMAGE}
    command: ["--createDatabase=true"]               # 库已由 DBA 建好、账号没有建库权限时去掉
    volumes:
      - ./app.conf:/conf/app.conf:ro                 # 只挂载单个文件，不要挂载整个 /conf 目录
      - ../init_data.json:/conf/init_data.json:ro    # 服务器上没有仓库时，把 init_data.json 复制到本目录并改成 ./init_data.json
      - ./logs:/logs                                 # 日志在 logs/casdoor.log
    ports:
      - "${CASDOOR_PORT:-8000}:8000"
    restart: unless-stopped
```

用 `docker run` 时挂载方式相同：

```bash
docker run -d --name casdoor --restart unless-stopped -p 8000:8000 \
  -v /data/casdoor/app.conf:/conf/app.conf:ro \
  -v /data/casdoor/init_data.json:/conf/init_data.json:ro \
  -v /data/casdoor/logs:/logs \
  <镜像仓库>/go-plat-auth/casdoor:v1.0.2026122101 --createDatabase=true
```

注意：

- **只挂载 `app.conf` 单个文件**。挂载整个 `/conf` 目录会把镜像里的其他文件一起盖掉。挂载的文件要让 uid 1000 能读。
- 不想把数据库密码写进 `app.conf` 时，`app.conf` 里留空，用环境变量 `dataSourceName_FILE` 指向密钥文件（环境变量优先于 `app.conf`）。
- 合并上游 Casdoor 后，对照 `casdoor/conf/app.conf` 看有没有新增配置项，同步到 `app.conf.example`。

本机验证（2026-12-21）：用 `deploy/prod` 的 compose 挂载 `app.conf` 启动，健康检查通过；发现文档的 `issuer` 是挂载文件里的 `origin`；
`/swagger` 不再提供接口文档（prod 生效）；日志写到宿主机的 `logs/casdoor.log`。

**本机验证环境：`deploy/p0`**（自带 MySQL，端口只绑定 127.0.0.1，用环境变量配置，框架为 dev 模式，只用于本机试用）：

```bash
cd deploy/p0
cat > .env <<'ENV'            # .env 已被 git 忽略，不要提交
MYSQL_ROOT_PASSWORD=<随机生成>
CASDOOR_ADMIN_PASSWORD=<随机生成>
ENV
CASDOOR_IMAGE=go-plat-auth/casdoor:dev docker compose up -d
# 打开 http://127.0.0.1:18000 ，用 admin / CASDOOR_ADMIN_PASSWORD 登录
```

上线注意：
- 前面放 HTTPS 反向代理，`origin` 填 HTTPS 地址；健康检查 `GET /api/health`。
- 多副本部署时共用同一个数据库，并配置 `redisEndpoint`。
- Casdoor 每 30 秒轮询投递一次 Webhook，权限变更一般 30 秒内通知到各系统。
- 默认密码、证书私钥、ClientSecret 等不写进仓库和镜像，用挂载的 `app.conf`（不提交）或密钥文件注入。

### 4. 部署变更通知中转（可选，建议）

不部署也能用：各系统每 60 秒核对一次策略版本。部署后改权限一般 30 秒内生效。

中转是一个 HTTP 接口，放在任意一个内网服务里（全公司一个即可），收到 Casdoor Webhook 后发布到 Redis，
各系统订阅后立即重载。代码见下文「二、业务系统接入」第 4 步，Casdoor 端配置见「三、管理端配置」第 6 步。

---

## 二、业务系统接入（代码）

### 1. 引入 SDK

```bash
go get github.com/magic-lib/go-plat-auth/sdk@latest
```

依赖：casbin v2.77.2（与 Casdoor 一致）、golang-jwt v5；用到变更通知时再引入 go-redis（v8、v9 都支持）。

### 2. 需要的配置

| 配置 | 从哪里来 |
|---|---|
| Casdoor 地址 | 部署时的内网地址，例如 `http://casdoor:8000` |
| 组织名 | 管理端「用户管理 → 组织」，例如 `zamloan` |
| 环境（可选） | 例如 `test`、`pro`、`release`，原样使用；填了之后实际组织为 `组织名-环境`，见第 10 节 |
| 域 | 本系统在权限里使用的域，例如 `credit`（与管理端配置权限时填的一致） |
| ClientId / ClientSecret | 管理端「身份认证 → 应用 → 本系统应用」。ClientSecret 放密钥配置，不写进代码 |
| 证书 PEM | 管理端「身份认证 → 证书」中本系统应用使用的证书（应用未单独指定时为 `cert-built-in`），复制「证书」内容（不是私钥） |
| Issuer | Casdoor 的 `origin`，也可以访问 `<Casdoor 地址>/.well-known/openid-configuration` 查看 `issuer` |

#### 登录方式：用自己的账号，或共享其他组织的账号

一个组织（下面以 `zamloan-test` 为例）要让业务系统能登录，先选一种方式：

| 方式 | 账号和登录应用在哪 | 适合 |
|---|---|---|
| **A. 用自己的登录** | 建在 `zamloan-test` 里 | 这个组织有自己的一批用户 |
| **B. 共享其他组织的登录** | 用 `zamloan` 的账号和应用 | 同一批人在多个组织或环境里都要用，不想重复建账号 |

**A. 用自己的登录**

管理端（用 `built-in/admin` 登录 Casdoor）：

1. 组织：「用户管理 → 组织」添加 `zamloan-test`。想重启后保留并自带通用模型和导航菜单，就在 `deploy/init_data.json` 里照 `zamloan` 加一段（见「三、1」）。
2. 应用：每个业务系统一个，「身份认证 → 应用 → 添加」，组织选 `zamloan-test`；回调地址、授权类型、令牌格式按「三、3」填，保存后记下 ClientId、ClientSecret。组织下要先有应用才能添加用户。
3. 证书：「身份认证 → 证书」里应用使用的证书（未单独指定时为 `cert-built-in`），复制「证书」内容，不是私钥。
4. 用户：「用户管理 → 用户 → 添加」，组织选 `zamloan-test`，设置用户名和初始密码，或配置钉钉、飞书等第三方登录。
5. 角色和权限：按「三、4」「三、5」配置。

业务系统：

| 配置 | 填什么 |
|---|---|
| 组织 | `zamloan-test`（或组织填 `zamloan`、环境填 `test`，两种写法等价，见「10.1」） |
| ClientId / ClientSecret | 第 2 步 `zamloan-test` 的应用 |
| 证书 PEM、Issuer | 第 3 步的证书；Issuer 同上表 |
| `casdoorauth.Config.Audience` | 第 2 步应用的 ClientId |

**B. 共享其他组织的登录**

`zamloan-test` 不建应用和用户，直接用 `zamloan` 的：

1. 申请：`zamloan-test` 的管理员在「Casbin 权限管理 → 账号共享」选登录组织 `zamloan`，点「申请使用」。
2. 审批：`zamloan` 的管理员（或全局管理员）在同一页「申请使用本组织账号的组织」里点「通过」。
3. 账号模式：一般保持默认「混用」（本组织和 `zamloan` 的用户都可授权）；要求同一个名字不能从两处登录时选「独占」。
4. 角色和权限：在 `zamloan-test` 里配置，用户下拉会列出 `zamloan` 的用户。

业务系统：

| 配置 | 填什么 |
|---|---|
| 组织 | 仍填 `zamloan-test`（从这里拉权限） |
| ClientId / ClientSecret | `zamloan` 的应用（审批通过后，它的凭证可以拉 `zamloan-test` 的策略、登记菜单） |
| 证书 PEM、Issuer | `zamloan` 应用使用的证书；Issuer 同上表 |
| `casdoorauth.Config.Audience` | `zamloan` 应用的 ClientId |

SDK 不用配置登录组织，Casdoor 导出策略时会一并下发，详见「10.2」。前端跳转的是 `zamloan` 应用的登录页，用户用 `zamloan` 的账号登录。

两种方式下，代码写法相同（见下面第 3 节），前端都走第 5 节的授权码流程。业务系统已有自己的登录、只接入鉴权时，见第 7 节。

### 3. 登录校验 + 接口鉴权

```go
import (
	"github.com/magic-lib/go-plat-auth/sdk/casdoorauth"
	"github.com/magic-lib/go-plat-auth/sdk/client"
	"github.com/magic-lib/go-plat-auth/sdk/enforcer"
	"github.com/magic-lib/go-plat-auth/sdk/middleware"
)

func newAuthMiddleware(ctx context.Context, cfg AuthConfig) (func(http.Handler) http.Handler, *enforcer.Enforcer, error) {
	c, err := client.New(client.Config{
		Endpoint:     cfg.CasdoorEndpoint,
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		Organization: cfg.Organization,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("new casdoor client: %w", err)
	}

	enf, err := enforcer.New(c, enforcer.Config{
		Domain:  cfg.Domain,
		OnError: func(err error) { logx.Errorf("reload policies: %v", err) },
	})
	if err != nil {
		return nil, nil, fmt.Errorf("new enforcer: %w", err)
	}
	if err := enf.Load(ctx); err != nil { // 启动时同步加载；失败则启动失败，避免全部拒绝
		return nil, nil, fmt.Errorf("load policies: %w", err)
	}
	enf.Start(ctx) // 后台每 60 秒核对版本

	v, err := casdoorauth.NewVerifier(casdoorauth.Config{
		CertificatePEM: []byte(cfg.CertificatePEM),
		Issuer:         cfg.Issuer,
		Audience:       cfg.ClientID, // 只接受签给本系统的令牌
	})
	if err != nil {
		return nil, nil, fmt.Errorf("new verifier: %w", err)
	}

	mw, err := middleware.New(middleware.Options{
		Verifier:   v,
		Authorizer: enf,
		Skipper:    func(r *http.Request) bool { return r.URL.Path == "/health" },
	})
	if err != nil {
		return nil, nil, fmt.Errorf("new auth middleware: %w", err)
	}
	return mw, enf, nil
}
```

挂到路由上：

```go
// net/http、chi
http.ListenAndServe(":8080", mw(mux))

// go-zero
server.Use(middleware.GoZero(mw))

// gin：在 gin 中间件里调用 mw 包装后的 handler，或对需要鉴权的路由组用 gin.WrapH
```

业务代码中取当前用户：

```go
claims, ok := middleware.ClaimsFromContext(r.Context())
// claims.UserID() == "zamloan/alice"，claims.Owner、claims.Name
```

中间件的结果：未带令牌或令牌无效 **401**；无权限 **403**；判定出错（例如策略从未加载成功）**500**。
可用 `Options.OnDenied` 改成本系统统一的错误格式。也可以不用中间件，直接调用 `enf.EnforceSubject(enforcer.Subject{Organization: "zamloan", Name: "alice"}, 资源, 动作)` 做按钮级、数据级判定；
组织和名称分开传入，为空、带 `/` 或首尾空格时返回 `enforcer.ErrInvalidSubject`。

#### 登记接口资源（可选，建议）

把要单独授权的接口登记到 Casdoor 后，管理员在权限页可以从下拉里选接口，不用手输路径。完整用法见「11. 接口权限：每个接口单独授权」。

### 4. 权限变更后立即生效（可选）

各业务系统订阅：

```go
import (
	"github.com/magic-lib/go-plat-auth/sdk/notify"
	"github.com/magic-lib/go-plat-auth/sdk/notify/redisv9" // go-redis v8 用 notify/redisv8
)

err := notify.Start(ctx, redisv9.New(rdb), notify.SubscribeOptions{
	Organization: cfg.Organization,
	OnError:      func(err error) { logx.Errorf("policy notify: %v", err) },
}, func(notify.Message) { enf.Notify() })
if err != nil {
	return fmt.Errorf("subscribe policy changes: %w", err)
}
```

中转（全公司只需部署一处）：

```go
relay, err := notify.NewWebhookHandler(notify.WebhookOptions{
	Publisher: redisv9.New(rdb),
	Token:     cfg.WebhookToken, // 与管理端 Webhook 的 X-Webhook-Token 一致
	OnError:   func(err error) { logx.Errorf("webhook relay: %v", err) },
})
if err != nil {
	return fmt.Errorf("new webhook relay: %w", err)
}
mux.Handle("/casdoor/webhook", relay) // 这个路径不要挂鉴权中间件，靠密钥校验
```

### 5. 前端登录流程（标准 OAuth2 授权码模式）

1. 未登录时跳转到 Casdoor：
   `<origin>/login/oauth/authorize?client_id=<ClientId>&response_type=code&redirect_uri=<本系统回调地址>&scope=openid profile&state=<随机值>`
2. 用户在 Casdoor 登录后回到 `redirect_uri?code=...&state=...`，前端校验 `state` 后把 `code` 交给本系统后端。
3. 后端用 `code` 换令牌（ClientSecret 只在后端使用）：
   `POST <Casdoor 地址>/api/login/oauth/access_token`，表单参数 `grant_type=authorization_code`、`client_id`、`client_secret`、`code`，
   返回 `access_token`、`refresh_token`、`expires_in`。
4. 前端之后调用接口时带 `Authorization: Bearer <access_token>`；过期后用 `grant_type=refresh_token` 刷新，或重新走第 1 步。
5. 退出登录：前端清除令牌，并跳转 `<origin>/api/logout?id_token_hint=<id_token>&post_logout_redirect_uri=<退出后回到的地址>&state=<随机值>`（OIDC 退出，同时结束 Casdoor 的登录会话）。

### 6. 非 Go 系统

可以直接调用 Casdoor 的远程判定接口 `POST /api/enforce`、`/api/batch-enforce`（每次请求都访问 Casdoor，本机实测约 7ms），
或调用 `GET /api/get-permission-policies` 拉策略后用对应语言的 Casbin 本地判定。

### 7. 只接入鉴权（服务已有自己的登录系统）

登录和鉴权可以分开使用：鉴权只需要 `client` + `enforcer`（可再加 `notify`），不需要 Casdoor 登录和 `casdoorauth`。
要解决的只有一件事：把本服务的登录用户对应到 Casbin 判定时的 subject。有两种做法：

| | 做法 A：用户放进 Casdoor | 做法 B：角色由本服务自己管理 |
|---|---|---|
| Casdoor 里维护 | 用户、角色成员、角色权限 | 只有角色和角色权限 |
| 本服务维护 | 登录 | 登录 + 用户拥有哪些角色 |
| 判定时传入 | `enforcer.Subject{Organization, Name: 用户名}` | 每个角色一个 `enforcer.Subject{Organization, Name: 角色名, Kind: enforcer.KindRole}` |
| 优点 | 谁有什么权限都在管理端统一查看和调整 | 不用同步用户，接入最快 |
| 代价 | 需要把用户同步到 Casdoor（新增、改名、离职） | 「谁是什么角色」分散在各服务中，管理端看不到 |

**做法 A：用户放进 Casdoor（推荐）**

把本服务的用户同步到 Casdoor（用户名保持一致，不需要密码，这些用户不会用 Casdoor 登录），在管理端给他们分配角色。
本服务登录后用 `enforcer.Subject`（组织、用户名分开传入，SDK 负责拼接和校验）判定：

```go
// 放在本服务自己的登录中间件之后；org 是组织名（例如 zamloan），从配置读取
func authorize(enf *enforcer.Enforcer, org string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user := currentUser(r) // 本服务登录得到的用户
			ok, err := enf.EnforceSubject(enforcer.Subject{
				Organization: org,
				Name:         user.Username, // 只传用户名，不要自己拼「组织/用户名」
			}, r.URL.Path, r.Method)
			if err != nil { // 含组织或用户名为空、带 "/" 等不合法输入（enforcer.ErrInvalidSubject）
				http.Error(w, "authorization unavailable", http.StatusInternalServerError)
				return
			}
			if !ok {
				http.Error(w, "permission denied", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
```

角色成员也可以通过 Casdoor 接口（`/api/update-role`）直接写入 `组织/用户名`，即使 Casdoor 里没有这个用户也能生效（已实测）；
但管理界面只能从已有用户中选择，写错名字也不会报错，所以仍建议先同步用户。

**做法 B：角色由本服务管理，Casdoor 只管「角色能做什么」**

Casdoor 里只建角色和权限，不放本服务的用户。本服务记录用户拥有的角色，判定时用 `EnforceAny` 逐个角色询问，任一角色允许即通过
（Casbin 中角色等于其自身，子角色继承同样生效，已实测）。按角色判定必须带 `Kind: enforcer.KindRole`，见下方「用户和角色的区分」：

```go
func allowedByRoles(enf *enforcer.Enforcer, org string, roleNames []string, obj, act string) (bool, error) {
	subjects := make([]enforcer.Subject, 0, len(roleNames))
	for _, name := range roleNames { // 例如 credit_auditor，不含组织
		subjects = append(subjects, enforcer.Subject{Organization: org, Name: name, Kind: enforcer.KindRole})
	}
	ok, err := enf.EnforceAny(subjects, obj, act)
	if err != nil {
		return false, fmt.Errorf("enforce roles: %w", err)
	}
	return ok, nil
}
```

**用户和角色的区分**

`enforcer.Subject` 用 `Kind` 区分用户和角色，不填时按用户处理：

```go
enforcer.Subject{Organization: "zamloan", Name: "alice"}                                   // 用户
enforcer.Subject{Organization: "zamloan", Name: "credit_auditor", Kind: enforcer.KindRole} // 角色
```

Casdoor 里用户和角色的 ID 格式相同（`组织/名称`），如果直接用这个 ID 判定，一个与角色同名的用户会被当成角色本身，拿到它的全部权限。
所以导出策略时角色 ID 统一加 `role:` 前缀（`role:zamloan/credit_auditor`），用户保持 `zamloan/alice`，SDK 按 `Kind` 拼出对应的 ID，
同名的用户和角色互不影响。另外 Casdoor 也禁止同一组织里用户名和角色名相同（新建、改名都会检查）；万一已有重名数据，导出接口会报错，要先改名。

注意：做法 B 下配置了「拒绝」效果的权限只对命中的那个角色生效，不会否决用户的其他角色；需要拒绝优先时用做法 A。

两种做法中，`enforcer` 的启动加载、定期核对、`notify` 变更通知都和上文相同；`middleware` 包要求 Casdoor 令牌，
自有登录的服务按上面的示例写自己的中间件即可。

---

### 8. 菜单权限：按人或角色查询可见的菜单树

菜单树（编码、名称、路由、图标、子菜单）由业务系统自己维护；Casdoor 只配「哪个角色能看哪个菜单编码」。
菜单用单独的域（如 `credit-menu`）和 `rbac-dom-code` 模型，动作统一填 `view`，所以业务系统里要另建一个 enforcer：

```go
menuEnf, err := enforcer.New(cli, enforcer.Config{Domain: "credit-menu"})
// Load、Start、变更通知与接口鉴权的 enforcer 相同

tree := []*menu.Item{ // 也可以从配置或数据库读出来
    {Code: "menu:credit", Name: "信审", Path: "/credit", Children: []*menu.Item{
        {Code: "menu:credit:list", Name: "信审列表", Path: "/credit/list"},
        {Code: "btn:credit:approve", Name: "审批", Extra: map[string]any{"type": "button"}},
    }},
}

// 启动时把菜单树登记到 Casdoor，权限页的资源类型选「菜单」后可以直接下拉选择编码
if _, err := menu.Register(ctx, cli, "credit-menu", tree); err != nil {
    log.Printf("登记菜单失败（不影响鉴权，只影响权限页下拉）: %v", err)
}

// 按人查：用户的所有角色、子角色都会算进去；按角色查：Name 填角色名，并加 Kind: enforcer.KindRole
res, err := menu.Filter(menuEnf, []enforcer.Subject{{Organization: "zamloan", Name: user.Name}}, tree, menu.Options{})
// res.Tree：可见的菜单树，直接返回给前端渲染
// res.Codes：有权限的编码列表，前端用来控制按钮
```

规则：

| 情况 | 结果 |
|---|---|
| 授权了父菜单 | 整棵子树都可见，不用逐个配置子菜单 |
| 只授权了子菜单 | 父菜单作为容器显示，返回的节点 `granted` 为 `false`，编码不会进 `Codes` |
| 某个编码被拒绝 | 它和它的子树都不可见，拒绝优先于允许（包括从子角色继承来的拒绝） |
| 传入多个主体 | 任一主体能看就可见；某个主体的拒绝不影响其他主体 |

`Filter` 不修改传入的树，`Extra` 里的业务字段原样带回。判定在本地内存进行，几百个节点也只要几毫秒。

#### 菜单节点和编码

`menu.Item` 的字段：

| 字段 | 说明 |
|---|---|
| `Code` | 菜单编码，**必填且整棵树内唯一**，权限按它配置；不能是 `*`（代表全部） |
| `Name` | 显示名称，权限页下拉里显示的就是它 |
| `Path`、`Icon` | 前端路由和图标，只给前端用，不参与判定，也不登记到 Casdoor |
| `Extra` | 业务系统自己的字段（排序、类型等），过滤时原样带回 |
| `Children` | 子菜单、按钮 |
| `Granted` | 只在过滤结果里有：`false` 表示本身没权限，只是因为子菜单可见才显示的容器 |

编码就是一个字符串，菜单模型 `rbac-dom-code` 做精确匹配，所以既可以用 `menu:credit:list` 这种编码，也可以**直接用路由地址**。建议：

| 节点 | 编码 | 例子 |
|---|---|---|
| 叶子菜单 | 路由地址（前端拿 `codes` 直接做路由守卫，不用再维护对照表），或 `menu:` 编码 | `/credit/list` 或 `menu:credit:list` |
| 目录（只用来展开子菜单） | 路由前缀或 `menu:` 编码 | `/credit` 或 `menu:credit` |
| 按钮 | 没有路由，只能用编码 | `btn:credit:approve` |

用路由地址当编码时注意：

- 前端改了路由，编码跟着变，已配置的权限会变成「已失效」，要在权限页重新选；路由经常变动的话还是用 `menu:` 编码，路由放在 `Path` 里。
- 带参数的详情页（如 `/order/:id`）不要登记成菜单，它的访问控制交给接口权限。
- 同一个路由在两处菜单出现时，编码会重复导致登记失败，其中一处要换编码。
- 菜单权限必须用 `rbac-dom-code`：`rbac-dom` 是 keyMatch2，路由里的 `*`、`:id` 会被当成通配符。
- 菜单要用单独的域（如 `credit-menu`），不要和接口权限的域（`credit`）混用，否则接口的通配规则（如 `/credit/*`）可能连带授权菜单。

#### 按人还是按角色查

`menu.Filter` 的主体是 `enforcer.Subject`：

```go
type Subject struct {
	Organization string // 组织名，例如 zamloan
	Name         string // 用户名或角色名，只填名称，不要自己拼「组织/名称」
	Kind         Kind   // 不填是用户（enforcer.KindUser）；按角色查填 enforcer.KindRole
}
```

```go
// 按人查：他所属的角色、子角色都会算进去（「我的菜单」接口用这个）
menu.Filter(menuEnf, []enforcer.Subject{{Organization: "zamloan", Name: "alice"}}, tree, menu.Options{})

// 按角色查：管理后台预览「这个角色能看到什么」
menu.Filter(menuEnf, []enforcer.Subject{{Organization: "zamloan", Name: "credit_auditor", Kind: enforcer.KindRole}}, tree, menu.Options{})

// 本服务自己管理用户的角色（做法 B）：把他的角色都传进去，菜单合并
menu.Filter(menuEnf, []enforcer.Subject{
	{Organization: "zamloan", Name: "credit_auditor", Kind: enforcer.KindRole},
	{Organization: "zamloan", Name: "order_viewer", Kind: enforcer.KindRole},
}, tree, menu.Options{})
```

组织或名称为空、带 `/`、首尾有空格时返回 `enforcer.ErrInvalidSubject`。`menu.Options.Action` 默认是 `view`，与权限页「查看」一致，一般不用改。

**多个角色怎么传**：每个角色一个 `Subject`，放进同一个切片。角色名通常存在本服务的数据库里，转换一下即可：

```go
func roleSubjects(org string, roleNames []string) []enforcer.Subject {
	subjects := make([]enforcer.Subject, 0, len(roleNames))
	for _, name := range roleNames { // 只放角色名，例如 credit_auditor，不含组织
		subjects = append(subjects, enforcer.Subject{Organization: org, Name: name, Kind: enforcer.KindRole})
	}
	return subjects
}

res, err := menu.Filter(menuEnf, roleSubjects("zamloan", user.Roles), tree, menu.Options{}) // 菜单
ok, err := enf.EnforceAny(roleSubjects("zamloan", user.Roles), r.URL.Path, r.Method)       // 接口
```

| 情况 | 结果 |
|---|---|
| 任一角色能看 | 可见，各角色的菜单合并 |
| 某个角色拒绝了某个菜单 | 只对这个角色生效，其他角色允许的照样可见 |
| 切片为空 | 什么都看不到 |
| 某个角色名不合法（空、带 `/`、首尾空格） | 整个调用返回 `enforcer.ErrInvalidSubject` |
| 角色在 Casdoor 里不存在 | 不报错，这个角色没有任何权限 |

只有角色由本服务自己管理（第 7 节的做法 B）时才需要传多个角色。用户已经在 Casdoor 里分配了角色（做法 A）时，
**只传用户本人一个 `Subject`**，他属于哪些角色、子角色由 SDK 自动算进去。

#### 示例：不同角色看到不同的菜单

**第 1 步：业务系统维护完整的菜单树**，每个节点一个唯一编码：

```text
信审 menu:credit
├─ 信审列表 menu:credit:list
├─ 导出 menu:credit:export
└─ 审批按钮 btn:credit:approve
订单 menu:order
├─ 订单列表 menu:order:list
└─ 退款 menu:order:refund
```

**第 2 步：Casdoor 里给每个角色配能看的编码**。「Casbin 权限管理 → 权限」，域都填 `credit-menu`，模型都选 `rbac-dom-code`，
资源类型选「**菜单**」，资源从下拉里选（显示为「信审 / 信审列表（menu:credit:list）」，可按名称或编码搜索；第一项「全部」即 `*`），
动作选「查看」；再在「角色」里把人加进角色（一个人可以属于多个角色，菜单合并）。

下拉里的编码有两个来源，都在「Casbin 权限管理 → 菜单资源」页查看：

| 来源 | 怎么加 | 后台能做什么 |
|---|---|---|
| 系统登记 | 业务系统启动时调用 `menu.Register`，每次只替换本系统上次登记的 | 只能改名称；下次登记会改回代码里的名称；不能删，代码里去掉后下次登记自动删除 |
| 手工添加 | 「菜单资源」页点「添加菜单编码」，填域、编码、名称、上级、排序 | 可改名称、上级、排序；没有子项时可删除 |

- 可以先在后台手工添加好菜单（例如业务系统还没上线时先配权限），之后业务系统登记同一个编码时**跳过、以手工的为准**；
  想交给业务系统维护，就先删掉手工的再登记。
- 上级可以是另一个来源的编码；系统登记的子项挂在手工的上级下时，登记请求里也要带上这个上级编码（会被跳过，只用于校验层级）。
- 下拉不能手输；编码被删除后，已配置的权限里会标「已失效」，照常生效，需要管理员手动移除。

| 角色 | 资源（菜单编码） | 效果 |
|---|---|---|
| 信审员 `credit_auditor` | `menu:credit:list` | 允许 |
| 信审主管 `credit_leader` | `menu:credit`（整个信审模块） | 允许 |
| 订单专员 `order_viewer` | `menu:order` | 允许 |
| 订单专员 `order_viewer` | `menu:order:refund` | 拒绝 |
| 超级管理员 `super_admin` | `*` | 允许 |

**第 3 步：业务系统提供「我的菜单」接口**，挂在登录校验中间件后面，前端登录后调用一次：

```go
// GET /api/my/menus
func MyMenus(w http.ResponseWriter, r *http.Request) {
    claims, ok := middleware.ClaimsFromContext(r.Context()) // 当前登录用户
    if !ok {
        http.Error(w, "unauthorized", http.StatusUnauthorized)
        return
    }
    res, err := menu.Filter(menuEnf,
        []enforcer.Subject{{Organization: claims.Owner, Name: claims.Name}},
        menuTree, menu.Options{})
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    _ = json.NewEncoder(w).Encode(map[string]any{"menus": res.Tree, "codes": res.Codes})
}
```

只传用户本人即可，他属于哪些角色、角色的子角色，SDK 会自动算进去。

**结果：同一个接口，不同的人拿到不同的菜单**

| 登录的人 | 看到的菜单 |
|---|---|
| 信审员 | 信审（容器）→ 信审列表 |
| 信审主管 | 信审 → 信审列表、导出、审批按钮 |
| 订单专员 | 订单 → 订单列表（退款被拒绝，看不到） |
| 既是信审员又是订单专员 | 以上两份合并 |
| 超级管理员 | 全部 |

前端用法：`menus` 渲染侧边栏；`codes` 控制按钮显示（例如有 `btn:credit:approve` 才显示审批按钮）；
路由守卫也用 `codes` 判断，防止直接输入地址访问。管理后台要「预览某个角色能看到什么」时，`Subject` 的 `Name` 填角色名，`Kind` 填 `enforcer.KindRole`。

注意：

- **菜单隐藏不等于安全**：菜单只决定看不看得见，后端接口仍要用接口域（如 `credit`）的权限鉴权，否则绕过页面直接调接口照样能操作。
  所以每个角色一般配两套权限：菜单编码一套，对应的接口路径一套。
- 改了角色的菜单权限后，部署了变更通知中转一般 30 秒内生效，最长 60 秒；前端要重新调用「我的菜单」（刷新页面或重新登录）才能看到新菜单。

### 9. 性能：判定不远程查询

SDK 判定时**不访问 Casdoor**，每个请求、每个人的判定都在本服务内存里完成。远程调用只有三种：

| 什么时候 | 做什么 | 频率 |
|---|---|---|
| 服务启动 | `Load` 拉一次本组织、本域的全部规则（所有角色权限和成员关系），加载到内存里的 casbin | 一次 |
| 定期核对 | 带上当前版本号问一次 Casdoor；没变化时只返回 `notModified`，不传规则 | 默认每 60 秒一次，整个服务一个定时器，与用户数无关 |
| 收到变更通知 | Casdoor 改了权限 → Webhook → Redis → 本服务立即重新拉取 | 只在管理员改配置时 |

每个请求在本地做的事：

- 登录校验：用配置的 Casdoor 证书在本地验 JWT 签名，不调 Casdoor；
- 接口鉴权、菜单过滤：在内存里的 casbin 上判定。菜单过滤是每个节点、每个主体各判定一次，几百个节点也只要几毫秒。

所以 1 个人和 1 万个人访问，Casdoor 的压力一样。需要注意：

- **改权限有延迟**：部署了变更通知一般 30 秒内生效，没部署最长 60 秒；可以用 `enforcer.Config.RefreshInterval` 调短核对间隔。
- **Casdoor 不可用时**：已加载的规则继续使用，判定不受影响，只是新的权限改动暂不生效；拉取失败不会清掉旧规则。
  但**服务启动时必须成功 `Load` 一次**，否则判定返回 `enforcer.ErrNotLoaded`。
- **重新加载**：先用新规则建好一个新的 casbin，再整体替换旧的；替换前的判定用旧规则，不会读到一半新一半旧的规则。
- **内存**：规则条数大约是「权限 × 资源 × 动作 × 域」加上成员关系条数。几千个用户、几百个菜单是几万条短字符串，几 MB 内存；
  规则多到几十万条时重新加载会变慢，但只在规则有变化时发生。

### 10. 多环境与账号共享

#### 10.1 多环境：一套 Casdoor 配置 test、pro 等多个业务环境

每个业务环境的角色和权限放在一个独立的组织里，名称为 `组织名-环境`，例如 `zamloan-test`、`zamloan-pro`。
环境名原样使用，叫 `pro` 还是 `release` 都可以，SDK 不做转换。同一个人可以在 test 是管理员、在正式环境只是普通员工。

```go
cli, err := client.New(client.Config{
	Endpoint:     cfg.CasdoorEndpoint,
	ClientID:     cfg.CasdoorClientID,     // 登录应用的凭证，见 10.2
	ClientSecret: cfg.CasdoorClientSecret,
	Organization: "zamloan",
	Env:          cfg.Env,                 // test、pro……；为空时就是 zamloan 本身
})
// 策略导出、菜单登记都自动使用 zamloan-test 这样的环境组织

enf, err := enforcer.New(cli, enforcer.Config{Domain: "credit"})
// 用自己的账号还是共享其他组织的账号，由 Casdoor 的审批结果决定，SDK 不用配置，见 10.2

ok, err := enf.EnforceSubject(enforcer.Subject{
	Organization: "zamloan",
	Env:          cfg.Env,                 // 与 client.Config 的 Env 一致
	Name:         user.Username,
}, r.URL.Path, r.Method)
```

- **传错环境会报错**：一个 enforcer 只加载一个组织的规则。`Subject` 的实际组织与已加载的不一致时（例如 test 服务里传了 `Env: "pro"`，
  或忘了传 `Env`），返回 `enforcer.ErrOrganizationMismatch`，而不是静默拒绝。`enf.Organization()` 可以查看已加载的组织。
- `Env` 不能带 `/`、首尾不能有空格，否则返回 `enforcer.ErrInvalidSubject`。

每个环境组织在管理端要准备：组织 `zamloan-test`；模型（启动时的自动初始化只建在不带环境的组织里，环境组织要在
「Casbin 权限管理 → 模型」里按同样的内容各建一份，权限引用时写 `zamloan-test/rbac-dom`）；角色、权限。
应用和用户按 10.2 选一种方式。

#### 10.2 账号：用自己的，也可以共享其他组织的

共享账号相当于一个账号在两个组织里都能用：`zamloan-test` 向 `zamloan` **申请使用它的账号**，`zamloan` 的管理员审批通过后生效。
组织名字不需要相关，任何组织之间都可以申请；一个组织可以同时使用多个组织的账号。

每个组织在「账号共享」页选一种**账号模式**：

| 模式 | 规则里可以有哪些用户 | 适合 |
|---|---|---|
| **混用**（默认） | 本组织的用户 + 已获准组织的用户，例如 `zamloan-test/alice` 和 `zamloan/bob` 同时授权 | 大多数情况，不用额外操作 |
| **独占** | 有已获准的组织后，只能是这些组织的用户；没有共享时仍用本组织的用户 | 要求同一个名字不能从两处登录，避免分不清是谁 |

- 混用模式没有额外限制，只会拒绝未获准组织的用户。
- 独占模式的检查（都只在选了独占时生效）：
  - 角色、权限里还有本组织的用户时，不能切到独占（已有共享时）、不能申请、不能审批通过，提示先移除；
  - 共享生效后，角色、权限里不能再加本组织的用户，保存失败；
  - 导出兜底：共享生效后规则里仍有本组织的用户（例如直接改了数据库），导出直接报错，SDK 沿用上一次的规则并通过 `OnError` 报出。
- 两种模式下，没获准的组织的用户都不能加进角色、权限；撤销共享后，该组织的用户不再导出。

**在管理端操作**（「Casbin 权限管理 → 账号共享」）：

1. 申请方（`zamloan-test` 的管理员）：在「本组织使用其他组织的账号」里选择登录组织 `zamloan`，点「申请使用」；
2. 审批方（`zamloan` 的管理员或全局管理员）：在「申请使用本组织账号的组织」里看到 `zamloan-test` 的申请，点「通过」或「拒绝」；
3. 通过后：
   - `zamloan-test` 的角色页、权限页，用户下拉框列出本组织和 `zamloan` 的用户（独占模式只列 `zamloan` 的）；
   - `zamloan` 的应用凭证可以调用 `zamloan-test` 的策略导出、菜单查询、菜单登记三个接口（其他接口仍然拒绝），业务系统只配 `zamloan` 的应用；
4. 撤销（审批方点「撤销共享」，或申请方「撤回申请」）立即生效：导出规则时不再包含 `zamloan` 的用户，他们在 `zamloan-test` 的权限马上失效；
   角色、权限里残留的这些用户需要手动移除后才能再次保存。之后可以重新申请、重新通过。

**SDK 不用配置**：策略导出时 Casdoor 一并返回账号模式（`loginMode`）、已通过的登录组织（`loginOrganizations`，按申请顺序）和
用户可以来自的组织（`userOrganizations`，按查找顺序），分别用 `enf.LoginOrganizations()`、`enf.UserOrganizations()` 查看。

- 登录校验中间件直接用令牌里的组织（`zamloan/alice`），与规则里的用户 ID 自动对得上，多个登录组织都支持；校验令牌的 `Audience` 填登录应用的 ClientId。
- 自己调用 `EnforceSubject` 时，按 `userOrganizations` 依次查找，取第一个在规则中出现的用户：混用模式**本组织优先**，再按申请顺序查登录组织；
  独占模式有共享时只查登录组织。同名用户在不同组织是不同的人，只取第一个，不会合并权限；需要精确指定时直接用 `enf.Enforce("hr/alice", obj, act)`。
- 审批或撤销不会触发 Webhook，SDK 在下一次版本核对（默认 60 秒）时更新。

| 写法 | 没有共享 | 混用，共享 `zamloan`、`hr` | 独占，共享 `zamloan`、`hr` |
|---|---|---|---|
| `Subject{Organization: "zamloan", Env: "test", Name: "alice"}` | `zamloan-test/alice` | 依次查 `zamloan-test/alice`、`zamloan/alice`、`hr/alice` | 依次查 `zamloan/alice`、`hr/alice` |
| `Subject{Organization: "zamloan", Env: "test", Name: "credit_auditor", Kind: enforcer.KindRole}` | `role:zamloan-test/credit_auditor` | 同左 | 同左 |

### 11. 接口权限：每个接口单独授权（接口资源）

每个接口（方法 + 路径）都可以单独授权，例如信审员能调 `GET /api/credit/list`，只有组长能调 `POST /api/credit/:id/approve`。
菜单和接口分开配：菜单决定看不看得见（见第 8 节），接口决定能不能调，后端以接口权限为准。

| 步骤 | 谁做 | 做什么 |
|---|---|---|
| 1. 登记接口 | 开发 | 服务启动时用 `api.Register` 把要授权的接口登记到 Casdoor，按模块分组 |
| 2. 查看、补充 | 管理员 | 「Casbin 权限管理 → 接口资源」页按域、模块查看；服务还没上线时可以先手工添加 |
| 3. 配置权限 | 管理员 | 权限页资源类型选「接口」，从下拉选接口和方法，授权给角色 |
| 4. 判定 | SDK | 中间件按「用户 + 请求路径 + 方法」判定，**代码不用改**（第 3 节的中间件） |

登记只决定权限页的下拉里有哪些接口，不参与判定：没登记的接口照样可以用资源类型「自定义」手填路径授权。

#### 11.1 代码：登记接口

**登记哪些接口由开发决定**，SDK 不会自动扫描全部路由。例如同一个组织的 C 端服务和 B 端服务，各自只登记自己的接口。

```go
import "github.com/magic-lib/go-plat-auth/sdk/api"

// c 是第 3 节创建的 *client.Client。在路由注册完成后、服务开始监听前调用一次。
func registerApis(ctx context.Context, c *client.Client) {
	// 方式一：明确列出要登记的接口
	n, err := api.Register(ctx, c, "credit", "信审", []api.Item{
		{Method: "GET", Path: "/api/credit/list", Name: "信审列表"},
		{Method: "GET", Path: "/api/credit/:id", Name: "信审详情"},
		{Method: "POST", Path: "/api/credit/:id/approve", Name: "审批"},
	})
	if err != nil {
		// 登记失败只影响权限页的下拉，不影响鉴权，记录日志即可，不必阻止服务启动
		log.Printf("register apis: %v", err)
		return
	}
	log.Printf("registered %d apis", n)
}
```

```go
// 方式二：从 gin 路由表里按条件挑选，名称用映射表补上（没写名称的在界面上显示路径）
routes := []api.Route{}
for _, r := range engine.Routes() {
	routes = append(routes, api.Route{Method: r.Method, Path: r.Path})
}
items := api.Select(routes, api.PathPrefix("/admin/credit/"), map[string]string{
	"GET /admin/credit/list":         "信审列表",
	"POST /admin/credit/:id/approve": "审批",
})
_, err := api.Register(ctx, c, "credit", "信审后台", items)
```

`api.Select` 的第二个参数是过滤条件，可以用 `api.PathPrefix(...)`，也可以自己写 `func(api.Route) bool`；传 `nil` 表示全部保留。

| 参数 | 说明 |
|---|---|
| 域 | 与 `enforcer.Config.Domain` 一致，例如 `credit`；权限也配在这个域 |
| 模块 | **必填**，按业务划分，例如「信审」「订单」「信审后台」；界面按模块分组、筛选 |
| 方法 | `GET`、`POST`、`PUT`、`PATCH`、`DELETE`、`HEAD`、`OPTIONS`，大小写都可以，存为大写 |
| 路径 | 路由模板，以 `/` 开头，例如 `/api/credit/:id`；要和服务收到的请求路径一致（服务挂在网关前缀后面时，按服务实际收到的路径写） |
| 名称 | 给管理员看的说明，可以不填 |

登记规则：

- **按「域 + 模块」整体替换**：每次登记只替换这个模块上次登记的接口，代码里删掉的接口下次登记时自动删除；
  其他模块不受影响，所以 C 端、B 端服务可以登记到同一个域的不同模块。
- 同一路径的不同方法是不同的接口，可以分别授权。
- 同一个接口已经被手工添加，或者已经被其他模块登记过时，跳过不登记；返回值是实际登记的数量。
- 账号共享时（见 10.2），用登录组织的应用凭证也可以给本组织登记。

#### 11.2 管理端：接口资源页

「Casbin 权限管理 → 接口资源」，先选组织：

- 上方可以按域、模块筛选，也可以搜索路径或名称；列表按「域 → 模块」分组，每行显示方法、路径、名称、来源。
- **添加接口**：填域、模块、方法、路径、名称、排序。适合服务还没上线时先配权限，或补登记代码里没登记的接口。

| 来源 | 怎么来的 | 可以改 | 可以删 |
|---|---|---|---|
| 系统登记 | 业务系统调用 `api.Register` | 只能改名称，下次登记会改回代码里的名称 | 不能删；代码里去掉后，下次登记自动删除 |
| 手工添加 | 在本页添加 | 模块、名称、排序（方法和路径不能改，要改就删掉重加） | 可以删 |

手工添加的优先：之后业务系统登记同一个接口时跳过，以手工的为准。想交给业务系统维护，先删掉手工的再登记。

#### 11.3 管理端：给角色配接口权限

「Casbin 权限管理 → 权限 → 添加」：

| 界面字段 | 填法 |
|---|---|
| 包含角色 | 授权给哪些角色 |
| 包含域 | 登记接口时用的域，例如 `credit`；填了域之后，下拉里才只显示这个域的接口 |
| 模型 | `zamloan/rbac-dom` |
| 资源类型 | **接口** |
| 资源 | 从下拉选，显示为「模块 / 名称（方法 路径）」，可以按模块、名称或路径搜索，可多选；「全部」即 `*` |
| 动作 | 只列出所选接口支持的方法，可多选；「全部」即 `*` |
| 效果 | 允许（拒绝用于从大范围里排除个别接口） |

示例：

| 角色 | 资源 | 动作 | 效果 |
|---|---|---|---|
| 信审员 | 信审 / 信审列表（`/api/credit/list`）、信审 / 信审详情（`/api/credit/:id`） | `GET` | 能查看，不能审批 |
| 信审组长 | 信审 / 审批（`/api/credit/:id/approve`） | `POST` | 再加一条：能审批 |
| 信审管理员 | 全部（`*`） | 全部（`*`） | 本域所有接口 |

- 一个人属于多个角色时，权限合并；同一个接口既有允许又有拒绝时，拒绝优先。
- 一条权限里的资源和动作是交叉组合：选了两个路径和 `GET`、`POST` 两个方法，就是 4 个接口都允许。
  只想授权其中一部分时，拆成多条权限。
- 路径按 `keyMatch2` 匹配：`/api/credit/:id` 匹配 `/api/credit/123`，不匹配 `/api/credit/123/approve`。
- 保存后，用 SDK 的系统一般 30 秒内生效（部署了中转），最长 60 秒。

#### 11.4 常见问题

- **权限页下拉里找不到刚登记的接口**：确认权限的「包含域」和登记时的域一致；刷新权限编辑页。
- **代码里改了接口路径**：下次登记后，旧路径从清单里删除。已配置的权限里，旧路径标「已失效」，照常导出，需要管理员手动换成新路径。
- **两个服务登记了同一个接口**：先登记的生效，后登记的跳过。每个接口只归一个模块，模块划分要和服务对应。
- **还没接 SDK 的系统**：可以先在接口资源页手工添加接口，或者直接用资源类型「自定义」手填路径。

## 三、管理端配置（Casdoor 界面）

用 `built-in/admin` 登录 Casdoor。对应关系：

| 业务概念 | Casdoor |
|---|---|
| 公司 | 组织 |
| 业务系统 | 应用（各自的 ClientId、回调地址） |
| 系统编码 | 权限里的「域」，与 SDK 的 `enforcer.Config.Domain` 一致 |
| 岗位 / 角色 | 角色 |
| 能访问哪些接口 | 权限：角色 + 域 + 资源（接口路径）+ 动作（HTTP 方法） |

### 1. 组织与模型（启动时自动初始化）

`deploy/init_data.json` 在 Casdoor 每次启动时自动写入数据库（compose 里配置了 `initDataFile` 和 `initDataMerge: "true"`）：

- 组织 `zamloan`，以及 `built-in`、`zamloan` 的导航栏项（已去掉「商业」「大语言模型 AI」）；
- `zamloan` 组织下的 3 个通用模型，配权限时在「模型」下拉里直接选。

合并模式：数据库里没有的就创建；已有的只覆盖文件里写到的字段（组织只改导航栏项，模型只改模型文本），用户、角色、权限等其他数据不动。
**以文件为准**：在界面上改了这些模型或导航栏项，下次重启会被文件覆盖，要改请改文件。新增组织时，在文件里加一段组织和同样的模型。

### 2. 选哪个模型

三个模型的请求格式相同（`用户, 域, 资源, 动作`），SDK 和策略导出都能用，区别只在资源和动作怎么匹配。都是拒绝优先。

| 模型 | 用途 | 资源写法 | 动作写法 |
|---|---|---|---|
| `rbac-dom` | 接口鉴权（常用） | 路径，支持 `/api/credit/*`（多级）、`/api/order/:id`（一级） | HTTP 方法大写，`*` 表示所有 |
| `rbac-dom-code` | 菜单、按钮权限码 | 权限码完全相同才匹配，如 `menu:credit:list`；`*` 表示所有 | 如 `view`、`click`，`*` 表示所有 |
| `rbac-dom-regex` | 规则复杂的接口 | 正则，如 `^/api/(credit\|order)/[0-9]+$` | 正则，如 `^(GET\|POST)$` |

注意：
- **权限码不要用 `rbac-dom`**：它把 `:xxx` 当路径参数，`menu:credit:list` 会同时放行 `menu:order:list`。权限码用 `rbac-dom-code`。
- 同一个域里的权限只能用同一个模型，否则策略导出会报错。接口和权限码要分开时，用两个域，例如 `credit`（接口）和 `credit-menu`（权限码），SDK 分别创建两个 enforcer。
- Casbin 自带的 ACL、不带域的 RBAC、ABAC 等模型请求格式不同，SDK 用不了，所以没有放进来。

`rbac-dom` 的模型文本（另外两个只有最后一行 `[matchers]` 不同，见 `deploy/init_data.json`）：

```ini
[request_definition]
r = sub, dom, obj, act

[policy_definition]
p = sub, dom, obj, act, eft

[role_definition]
g = _, _, _

[policy_effect]
e = some(where (p.eft == allow)) && !some(where (p.eft == deny))

[matchers]
m = g(r.sub, p.sub, r.dom) && r.dom == p.dom && keyMatch2(r.obj, p.obj) && (r.act == p.act || p.act == "*")
```

含义：用户通过角色获得某个域（系统）内的权限；资源支持 `/api/credit/*`、`/api/order/:id` 通配；动作填 `*` 表示所有方法；
有拒绝规则时拒绝优先。各系统按域区分，共用同一个模型。

### 3. 应用（每个业务系统一个）

「身份认证 → 应用 → 添加」：
- 组织选 `zamloan`，名称如 `app-credit`，显示名如「信审系统」。
- **回调地址**填本系统前端的登录回调地址（可多个，测试和正式环境分别添加）。
- **授权类型**至少勾选 `Authorization Code`、`Refresh Token`。
- **令牌格式** `JWT`，过期时间按需（例如 24 小时）。
- 保存后记下 **ClientId、ClientSecret**，交给本系统配置。
- 组织下必须先有应用才能添加用户。
- **登录页个性化**（按应用配置，不填用组织的）：「标题」是浏览器标签标题；「Logo」「Favicon」填图片地址，**都不填就不显示 Logo 和图标**；
  「界面定制」里可以配背景图（可分手机、深色模式）、表单位置、侧边面板 HTML、页脚 HTML（例如公司名和版本号）、表单 CSS。
  图片地址建议放在本公司能访问的地址上，登录页本身不再加载任何外网资源。
- **面容ID 登录**：在「用户管理 → 组织 → 编辑」打开「启用面容ID登录」（默认关闭），并且应用的登录方式里有「Face ID」，登录页才显示「面容ID」；
  关闭时后端也拒绝面容ID登录。人脸识别模型随镜像发布，不依赖外网。

### 4. 用户与角色

- 「用户管理 → 用户 → 添加」，组织选 `zamloan`，设置用户名和初始密码（或配置钉钉、飞书等第三方登录）。
- 「Casbin 权限管理 → 角色 → 添加」，组织选 `zamloan`：
  - 名称建议带系统前缀，例如 `credit_auditor`（信审员）、`credit_leader`（信审主管）。
  - 「用户」里加入成员；「子角色」用于继承：把 `credit_leader` 设为 `credit_auditor` 的子角色后，信审员的权限主管自动拥有。
  - 成员列表不会自动去重，添加时注意不要重复。

### 5. 权限

「Casbin 权限管理 → 权限 → 添加」，组织选 `zamloan`：

| 界面字段 | 填法 | 示例 |
|---|---|---|
| 包含角色 | 授权给哪些角色（也可以在「包含用户」直接选用户，但建议都走角色） | 信审员（zamloan/credit_auditor） |
| 包含域 | 系统编码，与 SDK 的 Domain 一致；输入后按回车 | `credit` |
| 模型 | 按上面「选哪个模型」选，同一个域只用一个模型 | `zamloan/rbac-dom` |
| 资源类型 | 接口权限选「**接口**」（从登记的接口资源中选，见第二部分「11. 接口权限」），未登记的接口选「**自定义**」手填；菜单权限选「**菜单**」（见上文「菜单权限」） | 接口 |
| 资源 | 「接口」：从下拉选路径，可多选，「全部」即 `*`；「自定义」：输入后按回车，可填多个 | `/api/credit/list` |
| 动作 | 「接口」：从所选接口的方法里选，或选「全部」；「自定义」：手动输入后按回车，HTTP 方法要**大写** | `GET` |
| 效果 | 允许 / 拒绝 | 允许 |
| 已启用 | 打开（未启用的权限不会导出） | |

- 资源类型不要选「API」：它的下拉里是 Casdoor 自己的接口（如 `/api/get-users`），不是业务系统的接口；业务系统的接口选「接口」。
- 动作不要选下拉里的「读 / 写 / 管理」：那是 Casdoor 的预设动作，和请求的 HTTP 方法对不上。
- `rbac-dom` 的路径写法：`/api/credit/list` 只匹配这一个；`/api/credit/*` 匹配其下任意多级，但不匹配 `/api/credit` 本身；`/api/order/:id` 只匹配一级。区分大小写，不含域名和 `?` 后的参数。
- 编辑页隐藏了用不到的字段（包含群组、适配器、申请者、审批者、审批时间、状态），见 `docs/casdoor-changes.md`。

一个权限可以有多个资源和动作；同一个系统的权限都填同一个域。保存后，用 SDK 的系统一般 30 秒内生效（部署了中转），最长 60 秒。

### 6. 超级管理员（拥有全部权限）

建一个角色（如 `super_admin`，「包含域」填它要管的所有域），再为每个域加一条权限：

| 域 | 模型 | 资源 | 动作 |
|---|---|---|---|
| 接口域（如 `credit`） | `rbac-dom` | `/*` | `*` |
| 菜单域（如 `credit-menu`） | `rbac-dom-code` | `*` | `*` |
| 用正则模型的域 | `rbac-dom-regex` | `.*` | `.*` |

- 每个系统（域）都要单独加，新接入一个系统就给超级管理员补一条。
- **拒绝规则仍然优先**：如果超级管理员同时属于某个配了拒绝规则的角色，被拒绝的那部分照样看不到。超级管理员不要再挂其他业务角色。
- 正则模型的资源和动作要填 `.*`，不能填 `*`（不是合法正则，判定会报错）；`rbac-dom` 填 `/*` 或 `*` 都能匹配所有路径。

### 7. 变更通知 Webhook（部署了中转时）

「管理工具 → Webhook 列表 → 添加」：
- **组织必须选 `built-in`**：其他组织的 Webhook 只能访问公网地址，发不到内网中转；挂在 built-in 下会收到所有组织的事件，SDK 按组织过滤。
- URL：中转地址，例如 `http://<内网服务>/casdoor/webhook`；方法 `POST`；内容类型 `application/json`。
- 请求头：`X-Webhook-Token` = 与中转配置一致的随机密钥。
- 事件：勾选角色、权限、用户、分组、模型的增删改与批量上传（`sdk/notify` 中的 `DefaultActions`）。
- 勾选「已启用」。投递记录在「管理工具 → Webhook 事件」中查看。

### 8. 验证配置

- 调用 `GET <Casdoor 地址>/api/get-permission-policies?owner=zamloan&domain=credit`（应用 ClientId/ClientSecret 走 Basic Auth），
  可以看到本系统 SDK 会加载的全部规则。

---

## 常用命令

```bash
make casdoor-sync    # 合并上游 Casdoor 更新（git subtree）
make casdoor-image   # 构建 Casdoor 镜像（默认 linux/amd64）
make sdk-check       # SDK 格式化、vet、构建、测试
```

## 约定

- 根目录不放 go.mod；`sdk/` 与 `casdoor/` 各自是独立的 Go 模块，`code/go.work` 中只加入 `sdk/`。
- 修改 `casdoor/` 与修改 `sdk/` 分开提交；对 Casdoor 的每处改动记录在 `docs/casdoor-changes.md`，不修改 `casdoor/ee/`（企业版协议）。
- `casdoor/LICENSE`（Apache-2.0）与 `casdoor/ee/LICENSE` 必须保留。
