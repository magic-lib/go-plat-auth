# 对 Casdoor 的改动记录

`casdoor/` 目录通过 git subtree 从 https://github.com/casdoor/casdoor 导入（Apache-2.0）。
每次修改 `casdoor/` 下的文件，在此登记，便于合并上游更新时处理冲突。

| 日期 | 文件 | 改动 | 原因 |
|---|---|---|---|
| 2026-12-20 | `casdoor/object/permission_export.go`（新增） | `GetPermissionPolicies`：展开组织下已启用权限的 p、g 规则，可按域、模型过滤，返回模型文本和版本号 | `permission_rule` 表只存 p 规则，g 规则（角色成员、子角色）运行时才计算，SDK 需要完整规则做本地判定 |
| 2026-12-20 | `casdoor/object/permission_export_test.go`（新增） | 过滤、排序、版本号的单元测试 | |
| 2026-12-20 | `casdoor/controllers/permission_export.go`（新增） | 接口 `GetPermissionPolicies`，带 `version` 且未变化时只返回 `notModified=true` | 同上 |
| 2026-12-20 | `casdoor/routers/router.go` | 新增一行路由 `GET /api/get-permission-policies` | 同上；合并上游时只需保留这一行 |
| 2026-12-20 | `casdoor/web/src/pages/PermissionEditPage.tsx` | 新增 `hiddenFields` 名单，隐藏包含群组、适配器、申请者、审批者、审批时间、状态；原字段数组改名 `allFields`，按名单过滤后传给页面 | 只用「角色 + 域 + 自定义资源/动作」授权，减少误填；隐藏字段的已有值保存时原样保留。合并上游时保留这三处改动 |

## 授权协议注意事项（导入时核对）

`casdoor/` 并非全部是 Apache-2.0：
- `casdoor/ee/` 与 `casdoor/web/src/ee/` 适用 **Casdoor Enterprise License**（见 `casdoor/ee/LICENSE`），其余文件为 Apache-2.0。
- 没有 Casdoor 的 License Key 时，可以在生产环境运行完整构建，但**只能使用无需 License Key 的功能**；企业版功能只能用于开发、测试、评估。
- **禁止**删除、禁用、修改或绕过 License Key 检查；禁止删除或修改 ee/LICENSE 与版权声明。
- 本仓库只修改 Apache-2.0 部分（见上表），`ee/` 与其 LICENSE 保持原样。如需修改 `ee/` 下的代码，先评估协议再动手。

## 新增接口：GET /api/get-permission-policies

导出一个组织下已启用权限的完整判定规则，供 SDK 加载到本地 Casbin enforcer。

| 参数 | 必填 | 说明 |
|---|---|---|
| `owner` | 是 | 组织名，例如 `zamloan` |
| `domain` | 否 | 只导出该域（业务系统）的规则，例如 `credit` |
| `model` | 否 | 只导出使用该模型的权限，例如 `zamloan/rbac-dom`；不传时要求这些权限用同一个模型，否则报错 |
| `version` | 否 | 调用方已有的版本号；与当前一致时返回 `notModified=true`，不带规则 |

返回 `data` 字段：`owner`、`domain`、`model`、`modelText`、`permissionIds`、`policies`（p 规则）、`groupingPolicies`（g 规则）、`version`、`notModified`。

- `modelText` 是 Casdoor 实际使用的模型：`policy_definition` 已补齐到 6 列，末列为 `permissionId`，与 `policies` 的列数一致，可直接用 `model.NewModelFromString` 加载。
- `version` 是模型和排序后规则的 sha256，内容不变则不变，SDK 用它跳过无变化的拉取。
- 鉴权沿用 Casdoor 的规则：全局管理员、该组织管理员，或**该组织下应用**的 clientId/clientSecret（Basic Auth）可以读；其他组织的应用凭证会被拒绝。

本地验证（P0 环境，2026-12-20）：
- credit、manager 两个域及不限域时导出的规则正确；角色成员变化后版本号改变，恢复后版本号回到原值。
- 未登录被拒绝；`app-credit` 凭证可读 `zamloan`，读 `built-in` 返回 Unauthorized operation。
- 用 casbin v2.77.2 加载导出的模型和规则做本地判定，6 个用例与 Casdoor 远程判定结果一致。
