# go-plat-auth

统一权限鉴定：一个服务为多个业务系统提供登录和权限判定。

| 目录 | 说明 |
|---|---|
| `sdk/` | Go SDK（独立 go.mod）：校验 Casdoor JWT、加载策略并在本地判定、策略变更通知、go-zero / gin 中间件、用户同步 |
| `casdoor/` | Casdoor 源码（git subtree 导入，独立 go.mod），负责统一登录、用户和角色权限管理界面，构建为独立镜像 |
| `deploy/` | 本地验证与部署配置 |
| `docs/` | 开发方案与对 Casdoor 改动的记录 |

## 常用命令

```bash
make casdoor-sync    # 合并上游 Casdoor 更新
make casdoor-image   # 构建 Casdoor 镜像（linux/amd64）
make sdk-check       # SDK 格式化、vet、构建、测试
```

## 约定

- 根目录不放 go.mod；`sdk/` 与 `casdoor/` 各自是独立的 Go 模块，`code/go.work` 中只加入 `sdk/`。
- 修改 `casdoor/` 与修改 `sdk/` 分开提交；对 Casdoor 的每处改动记录在 `docs/casdoor-changes.md`。
- `casdoor/LICENSE`（Apache-2.0）必须保留。
