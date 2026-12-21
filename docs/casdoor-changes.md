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
| 2026-12-21 | `casdoor/object/menu_item.go`、`menu_item_test.go` | `menu_item` 新增 `source` 列（`Manual`/`Sdk`）；登记只替换 `Sdk` 的（旧数据 `source` 为空视为 `Sdk`），跳过与手工同名的编码；新增 `AddMenuItem`、`UpdateMenuItem`、`DeleteMenuItem` 及上级校验（同域、不成环） | 菜单资源可以在后台手工添加，也可以由业务系统登记，互不覆盖 |
| 2026-12-21 | `casdoor/controllers/menu_item.go`、`routers/router.go` | 新增 `POST /api/add-menu-item`、`update-menu-item`、`delete-menu-item` | 同上；合并上游时保留这三行路由 |
| 2026-12-21 | `casdoor/web/src/pages/MenuItemPage.tsx`（新增）、`backend/MenuItemBackend.ts`、`App.tsx`、`lib/nav.ts`、`components/common/NavItemTree.tsx`、`locales` | 新页面「Casbin 权限管理 → 菜单资源」：按组织、域查看树形菜单和来源，手工添加、编辑、删除；`deploy/init_data.json` 导航加入 `/menu-items` | 同上 |
| 2026-12-21 | `casdoor/object/api_item.go`、`api_item_test.go`（新增）、`object/ormer.go` | 新表 `api_item`（主键 组织、域、方法、路径；模块、名称、排序、来源），`GetApiItems`、`RegisterApiItems`（事务内按「域 + 模块」替换系统登记的，跳过手工添加和其他模块的同一接口）、`AddApiItem`、`UpdateApiItem`、`DeleteApiItem` | 业务系统的接口可登记或手工添加，权限页「接口」资源类型据此下拉；单独建表是因为菜单编码常常就是路由路径 |
| 2026-12-21 | `casdoor/controllers/api_item.go`（新增）、`routers/router.go`、`authz/login_trust.go` | 新增 `GET /api/get-api-items`、`POST /api/register-api-items`、`add-api-item`、`update-api-item`、`delete-api-item`；账号共享时登录组织的应用也可调用查询、登记两个接口 | 同上；合并上游时保留这五行路由 |
| 2026-12-21 | `casdoor/web/src/pages/ApiItemPage.tsx`（新增）、`backend/ApiItemBackend.ts`（新增）、`pages/PermissionEditPage.tsx`、`lib/enum-labels.tsx`、`App.tsx`、`lib/nav.ts`、`components/common/NavItemTree.tsx`、`locales` | 新页面「Casbin 权限管理 → 接口资源」：按域、模块分组，可筛选、搜索、手工增删改；权限页新增资源类型 `Endpoint`（「接口」），资源从清单选路径，动作从所选接口的方法里选；`deploy/init_data.json` 导航加入 `/api-items` | 同上 |
| 2026-12-21 | `casdoor/object/login_trust.go`、`login_trust_test.go`（新增）、`object/ormer.go` | 新表 `login_trust`（主键 申请组织、登录组织），申请、审批（通过/拒绝/撤销）、撤回；`a.sync(new(LoginTrust))` 建表 | 账号共享：一个组织申请使用另一个组织的账号，登录组织审批 |
| 2026-12-21 | `casdoor/controllers/login_trust.go`（新增）、`routers/router.go` | 接口 `get-login-trusts`、`get-login-trust-requests`、`apply-login-trust`、`review-login-trust`、`delete-login-trust`，新增 5 行路由 | 同上；请求体 `owner` 是操作方组织，沿用 Casdoor 的组织管理员鉴权；合并上游时保留这几行 |
| 2026-12-21 | `casdoor/object/role.go`、`object/permission.go`（`checkPermissionValid`） | 角色、权限保存时检查用户来源：没有共享时只能是本组织的用户，共享生效后只能是登录组织的用户；角色、权限里有本组织用户时不能申请、不能通过 | 自己的账号和共享账号二选一，混用分不清登录来源 |
| 2026-12-21 | `casdoor/object/permission_export.go`、`controllers/permission_export.go` | 导出新增 `loginOrganizations`（已通过的登录组织，按申请顺序，计入版本号）；去掉不属于允许来源的用户规则，共享生效后仍有本组织用户时报错 | 撤销共享后权限立即失效；SDK 不用配置登录组织 |
| 2026-12-21 | `casdoor/authz/login_trust.go`、`login_trust_test.go`（新增）、`casdoor/authz/authz.go` | 应用凭证可以对「已获准使用本组织账号」的组织调用策略导出、菜单查询、菜单登记三个接口（`IsAllowed` 应用分支新增一处判断） | 共享账号时业务系统只配登录组织的应用；合并上游时保留这一处判断 |
| 2026-12-21 | `casdoor/web/src/pages/LoginTrustPage.tsx`、`backend/LoginTrustBackend.ts`（新增）、`App.tsx`、`lib/nav.ts`、`components/common/NavItemTree.tsx`、`locales/zh`、`locales/en/data.json`、`hooks/use-options.ts`、`pages/RoleEditPage.tsx`、`pages/PermissionEditPage.tsx` | 「Casbin 权限管理 → 账号共享」页面（申请、审批、撤销、撤回）；角色、权限页的用户下拉加上已通过的登录组织的用户（`useSharedUserOptions`） | 同上 |
| 2026-12-21 | `casdoor/object/login_mode.go`（新增）、`login_trust.go`、`permission_export.go`、`controllers/login_trust.go`、`routers/router.go`、`object/ormer.go` | 新表 `login_mode`（组织的账号模式：`Mixed` 默认 / `Exclusive`），接口 `GET /api/get-login-mode`、`POST /api/set-login-mode`；二选一的检查只在独占模式生效；导出新增 `loginMode`、`userOrganizations`（计入版本号） | 默认允许本组织账号和共享账号混用，需要时再切独占；合并上游时保留两行路由和建表 |
| 2026-12-21 | `casdoor/web/src/pages/LoginTrustPage.tsx`、`backend/LoginTrustBackend.ts`、`hooks/use-options.ts`、`locales` | 「账号共享」页新增「账号模式」单选；角色、权限页用户下拉按 `userOrganizations` 列出 | 同上 |
| 2026-12-21 | `casdoor/web/src/hooks/use-page-organization.ts`（新增）、`pages/LoginTrustPage.tsx`、`pages/MenuItemPage.tsx`、`pages/ApiItemPage.tsx` | 账号共享、菜单资源、接口资源三页跟随顶部选中的组织：顶部选了组织时页面直接用它、不再显示页面内的组织选择；顶部为「全部」时保留页面内选择（全局管理员），切换组织时清空域、模块、登录组织 | 同上 |
| 2026-12-21 | `casdoor/web/index.html`、`routers/branding.go` | 默认图标改为 `<link rel="icon" href="data:," />`（不加载任何图标），去掉指向 cdn.casbin.org 的 apple-touch-icon 和 manifest；组织配了图标时整行替换为组织的图标，有应用时在 `</head>` 前补 manifest 链接；去掉启动动画 SVG 的命名空间地址 | 登录页不出现、不请求外网地址；合并上游时保留 |
| 2026-12-21 | `casdoor/conf/conf.go`、`conf/app.conf`、`deploy/prod/app.conf.example` | `staticBaseUrl` 不再默认 `https://cdn.casbin.org`，默认为空（本服务） | 同上；为空时下发的前端文件里 cdn 地址也被替换成相对路径 |
| 2026-12-21 | `casdoor/object/init.go`、`web/src/pages/defaults.ts`、`pages/organization-defaults.ts` | 初始化和新建组织、应用、用户时，图标、Logo、默认头像、首页地址不再填 Casdoor 的 cdn 地址，留空 | 同上 |
| 2026-12-21 | `casdoor/web/src/lib/setting.tsx`、`components/auth/AuthLayout.tsx`、`components/layout/Sidebar.tsx`、`components/layout/PoweredBy.tsx`、`hooks/use-application-chrome.ts` | Logo 只用应用或组织自己配置的，没有就不显示（登录页不显示 Logo，侧边栏显示组织名）；去掉「Powered by Casdoor」及其图片和链接；未登录时不设置默认图标 | 用户要求：组织可以自己配置 Logo，没有就不展示 |
| 2026-12-21 | `casdoor/web/src/components/common/LanguageSelect.tsx`、`components/common/RegionSelect.tsx`、`lib/setting.tsx` | 语言、国家地区、手机区号下拉去掉国旗图片，只显示文字（删除 `getCountryImage`） | 国旗图片来自 cdn |
| 2026-12-21 | `casdoor/web/public/face-models/`（新增 7 个文件，约 7 MB）、`components/common/FaceRecognitionModal.tsx` | 人脸识别模型（tiny_face_detector、face_landmark_68、face_recognition，从 cdn.casbin.org/casdoor/models 下载）随镜像发布，从 `/face-models` 加载 | 面容ID 不依赖外网；目录不叫 `models`，避免和「模型」页面路由 `/models` 冲突 |
| 2026-12-21 | `casdoor/object/organization.go`、`controllers/auth.go`、`web/src/pages/auth/LoginPage.tsx`、`pages/OrganizationEditPage.tsx`、`locales` | 组织新增「启用面容ID登录」开关（`enableFaceId`，默认关闭）：关闭时登录页隐藏「面容ID」，后端也拒绝面容ID登录；开启后还要应用的登录方式里有「Face ID」才显示 | 用户要求：面容ID 按组织配置 |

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

返回 `data` 字段：`owner`、`domain`、`model`、`modelText`、`permissionIds`、`policies`（p 规则）、`groupingPolicies`（g 规则）、`loginOrganizations`（已获准使用其账号的组织，按申请顺序）、`version`、`notModified`。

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

**POST /api/register-menu-items**：用请求体替换一个域里业务系统登记的菜单编码（事务内先删后插，来源记为 `Sdk`）；
手工添加（来源 `Manual`）的编码保留，请求里同名的跳过。

```json
{"owner": "zamloan", "domain": "credit-menu", "items": [
  {"code": "menu:credit", "name": "信审"},
  {"code": "menu:credit:list", "name": "信审列表", "parentCode": "menu:credit"}
]}
```

- 校验：组织存在；域、编码不能为空；编码不能重复，不能是 `*`；父编码必须在同一次登记里。返回实际登记的数量（不含跳过的）。`items` 为空会清空该域里业务系统登记的部分。
- 鉴权沿用 Casdoor 的规则（按请求体的 `owner` 判断）：该组织下应用的 clientId/clientSecret 或管理员可以登记；已获准使用本组织账号的组织（账号共享），本组织的应用也可以给它登记；其他组织的应用凭证返回 Unauthorized operation。

**GET /api/get-menu-items?owner=&domain=**：按登记顺序返回菜单编码（含 `source`），不传 `domain` 返回该组织所有域。

**手工维护**（请求体都是一个菜单项 `{"owner","domain","code","name","parentCode","sort"}`，鉴权同上）：

| 接口 | 说明 |
|---|---|
| `POST /api/add-menu-item` | 手工添加；编码不能已存在、不能是 `*`；名称必填；上级必须在同一个域且不能成环 |
| `POST /api/update-menu-item` | 手工的可改名称、上级、排序；系统登记的只能改名称（下次登记会改回） |
| `POST /api/delete-menu-item` | 只能删手工的，且没有子项；系统登记的由业务系统不再登记时自动删除 |

登记只影响权限页的下拉，不参与判定：已配置的权限即使编码不再登记，也照常导出和生效，界面上标「已失效」便于清理。

本地验证（P0 环境，2026-12-21）：启动后自动建表；`app-credit` 凭证登记 `zamloan` 成功、登记 `built-in` 被拒绝；
「菜单」类型的权限下拉显示层级路径、名称可搜索、不能手输、未登记编码标「已失效」；SDK 按该权限过滤菜单结果正确。

## 新增接口：接口资源登记

**POST /api/register-api-items**：用请求体替换一个域里某个模块由业务系统登记的接口（事务内先删后插，来源记为 `Sdk`）。

```json
{"owner": "zamloan", "domain": "credit", "module": "信审", "items": [
  {"method": "GET", "path": "/api/credit/list", "name": "信审列表"},
  {"method": "POST", "path": "/api/credit/:id/approve", "name": "审批"}
]}
```

- 校验：组织存在；域、模块不能为空；方法只能是 GET、POST、PUT、PATCH、DELETE、HEAD、OPTIONS（不区分大小写，存为大写）；路径以 `/` 开头；同一方法 + 路径不能重复。
- 只替换本模块系统登记的；手工添加的、其他模块已登记的同一接口跳过。返回实际登记的数量。`items` 为空会清空该模块系统登记的接口。
- 鉴权同菜单登记（按请求体的 `owner`）。

**GET /api/get-api-items?owner=&domain=&module=**：按域、模块、登记顺序返回，`domain`、`module` 可不传。

**手工维护**（请求体是一个接口 `{"owner","domain","method","path","module","name","sort"}`）：`add-api-item` 手工添加（模块、名称必填）；
`update-api-item` 手工的可改模块、名称、排序，系统登记的只能改名称；`delete-api-item` 只能删手工的。

## 账号共享（login_trust）

一个组织（例如 `zamloan-test`）申请使用另一个组织（例如 `zamloan`）的账号，由登录组织的管理员审批；
一个组织可以同时使用多个组织的账号。账号模式默认混用（本组织账号和共享账号都可授权），可切为独占（有共享时只用共享账号）。用法见 README「10.2」。

| 接口 | 请求 | 由谁调用 |
|---|---|---|
| `GET /api/get-login-trusts?owner=` | 本组织的申请 | 申请组织 |
| `GET /api/get-login-trust-requests?owner=` | 申请使用本组织账号的记录 | 登录组织 |
| `POST /api/apply-login-trust` | `{"owner": 申请组织, "name": 登录组织}` | 申请组织；已拒绝、已撤销的可以重新申请 |
| `POST /api/review-login-trust` | `{"owner": 登录组织, "name": 申请组织, "state": "Approved"/"Rejected"/"Revoked"}` | 登录组织 |
| `POST /api/delete-login-trust` | `{"owner": 申请组织, "name": 登录组织}` | 申请组织（撤回） |
| `GET /api/get-login-mode?owner=` | 账号模式和 `userOrganizations` | 本组织 |
| `POST /api/set-login-mode` | `{"owner": 本组织, "mode": "Mixed"/"Exclusive"}` | 本组织；已有共享时切独占需先移除本组织用户 |

本地验证（P0 环境，2026-12-21）：
- 流程脚本 30 项全部通过：未申请时导出不含 `zamloan` 用户、`zamloan` 应用拉策略被拒、保存含 `zamloan` 用户的角色被拒；
  角色里有本组织用户时申请被拒；`zamloan-test` 凭证不能审批自己的申请；通过后导出包含 `zamloan` 用户和 `loginOrganizations`、
  `zamloan` 应用可拉策略、不能再给本组织用户授权、`zamloan` 应用读 `zamloan-test` 的用户仍被拒；撤销、撤回后立即恢复。
- SDK 用 `zamloan` 的应用凭证实测：不配置登录组织即可加载 `zamloan-test` 的策略，`EnforceSubject` 判定 bob、carol 允许、alice 拒绝，
  `zamloan` 用户的真实令牌经中间件 GET 200、POST 403，往 `zamloan-test` 登记菜单成功。
- 界面：「账号共享」页申请、通过、撤回（带确认框）正常；共享生效后 `zamloan-test` 的角色页用户下拉只列出 `zamloan` 的用户。测试数据已删除。

账号模式验证（P0 环境，2026-12-21）：流程脚本只有一项未通过，这一项是脚本写法问题（检查的角色没绑定权限，本来就不导出），
改用已绑定权限的角色补测通过。覆盖：默认混用；未共享时可切独占；独占下角色有本组织用户时申请被拒；混用下有本组织用户也能申请、通过，
导出同时包含本组织和 `zamloan` 的用户，`userOrganizations` 为 `[zamloan-test, zamloan]`；有本组织用户时切独占被拒，移除后可切；
独占下不能给本组织用户授权，导出 `userOrganizations` 为 `[zamloan]`；未知模式被拒。SDK 实测 `UserOrganizations()` 为本组织在前，
混用下 bob、carol 允许、alice 拒绝，中间件 GET 200、POST 403。界面「账号模式」单选显示正常。测试数据已删除。

本地验证接口资源（P0 环境，2026-12-21）：接口脚本 14 项通过（手工添加、重复/非法方法/缺模块报错、登记缺模块报错、
登记跳过手工接口、两个模块登记到同一个域互不覆盖、登记项只能改名称且不能删、再次登记只替换本模块、手工项可改模块）；
SDK 用应用凭证 `api.Register` + `api.Select` 登记成功，模块为空报错；建一条资源类型「接口」的权限（`/sdk/credit/:id` + `POST` 授权 alice），
enforcer 判定 alice POST 允许、GET 拒绝、其他接口拒绝、bob 拒绝；接口资源页按模块分组、权限页下拉核对正常。测试数据已删除。

本地验证登录页去外网（P0 环境，2026-12-21）：登录页 HTML 里只剩本服务地址（令牌签发方 `casdoor-issuer`）；浏览器打开登录页、展开语言菜单，没有任何外网请求，没有图片；
「面容ID」在组织未开启时隐藏，后端用面容ID登录返回「未启用」；开启后显示「面容ID」页签；`/face-models/` 下的模型文件能取到，前端模型地址为 `/face-models`。
P0 里内置组织的图标、默认头像，内置应用的 Logo、首页地址，admin 的头像原来是 cdn 地址，已清空。

