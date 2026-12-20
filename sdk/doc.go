// Package sdk 是 go-plat-auth 的 Go SDK：校验 Casdoor 签发的 JWT，按系统加载权限策略并在本地判定，
// 接收策略变更通知后重新加载，并提供 go-zero（net/http）与 gin 中间件。
package sdk
