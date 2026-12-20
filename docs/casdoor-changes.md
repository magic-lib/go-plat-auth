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
| 2026-12-21 | `casdoor/object/menu_item.go`、`menu_item_test.go`（新增） | 新表 `menu_item`（主键 组织、域、编码），`GetMenuItems`、`RegisterMenuItems`（事务内整体替换一个域）及校验 | 业务系统登记菜单编码，权限页据此提供下拉 |
| 2026-12-21 | `casdoor/controllers/menu_item.go`（新增） | 控制器 `GetMenuItems`、`RegisterMenuItems` | 同上 |
| 2026-12-21 | `casdoor/routers/router.go` | 新增两行路由 `GET /api/get-menu-items`、`POST /api/register-menu-items` | 同上；合并上游时保留这两行 |
| 2026-12-21 | `casdoor/object/ormer.go` | 新增 `a.sync(new(MenuItem))` | 启动时自动建表；合并上游时保留 |
| 2026-12-21 | `casdoor/web/src/pages/PermissionEditPage.tsx` | 资源类型「菜单」：资源从登记清单下拉选择（显示层级路径，名称可搜索，不能手输，未登记的标「已失效」），动作只能选 view 或全部 | 菜单编码不用手输，避免填错 |
| 2026-12-21 | `casdoor/object/subject_name.go`（新增）、`subject_name_test.go`（新增）、`permission_export.go` | 策略导出时角色 ID 加 `role:` 前缀（p 规则第一列、g 规则前两列）；存在同名用户和角色时导出报错 | 用户和角色 ID 格式相同，同名用户会被当成角色本身而越权 |
| 2026-12-21 | `casdoor/object/user.go`、`casdoor/object/role.go` | `AddUser`、`UpdateUser`（改名）检查同组织无同名角色；`AddRole`、`UpdateRole`（改名）检查同组织无同名用户 | 同上，从源头避免重名；合并上游时保留这几处检查 |
| 2026-12-21 | `casdoor/web/src/backend/MenuItemBackend.ts`（新增）、`lib/enum-labels.tsx`、`locales/zh`、`locales/en/data.json` | 查询登记清单的前端接口；资源类型新增 `Menu`；新增文案「菜单」「已失效」「查看」 | 同上 |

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
- 角色 ID 加 `role:` 前缀（`role:zamloan/credit_auditor`），用户 ID 不变；分组本来就带 `group:` 前缀。同组织存在同名的用户和角色时返回错误，不导出规则（2026-12-21 起）。

本地验证（P0 环境，2026-12-20）：
- credit、manager 两个域及不限域时导出的规则正确；角色成员变化后版本号改变，恢复后版本号回到原值。
- 未登录被拒绝；`app-credit` 凭证可读 `zamloan`，读 `built-in` 返回 Unauthorized operation。
- 用 casbin v2.77.2 加载导出的模型和规则做本地判定，6 个用例与 Casdoor 远程判定结果一致。

角色前缀与重名检查（P0 环境，2026-12-21）：
- 导出的 p、g 规则中角色均为 `role:zamloan/...`，用户为 `zamloan/...`。
- 新建与角色同名的用户、新建与用户同名的角色、用户改名为角色名、角色改名为用户名，4 种情况都被拒绝，数据未变。
- SDK 加载导出规则：alice、carol 用户允许，bob 拒绝；`credit_auditor`、`credit_leader` 按角色允许；按用户查 `credit_auditor` 拒绝。

## 新增接口：菜单编码登记

**POST /api/register-menu-items**：用请求体整体替换一个域登记的菜单编码（事务内先删后插）。

```json
{"owner": "zamloan", "domain": "credit-menu", "items": [
  {"code": "menu:credit", "name": "信审"},
  {"code": "menu:credit:list", "name": "信审列表", "parentCode": "menu:credit"}
]}
```

- 校验：组织存在；域、编码不能为空；编码不能重复，不能是 `*`；父编码必须在同一次登记里。返回登记的数量。`items` 为空会清空该域。
- 鉴权沿用 Casdoor 的规则（按请求体的 `owner` 判断）：该组织下应用的 clientId/clientSecret 或管理员可以登记；其他组织的应用凭证返回 Unauthorized operation。

**GET /api/get-menu-items?owner=&domain=**：按登记顺序返回菜单编码，不传 `domain` 返回该组织所有域。

登记只影响权限页的下拉，不参与判定：已配置的权限即使编码不再登记，也照常导出和生效，界面上标「已失效」便于清理。

本地验证（P0 环境，2026-12-21）：启动后自动建表；`app-credit` 凭证登记 `zamloan` 成功、登记 `built-in` 被拒绝；
「菜单」类型的权限下拉显示层级路径、名称可搜索、不能手输、未登记编码标「已失效」；SDK 按该权限过滤菜单结果正确。
