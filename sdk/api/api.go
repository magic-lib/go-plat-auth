// Package api 把业务系统的接口登记到 Casdoor，供权限页「接口」资源类型下拉选择。
//
// 登记哪些接口由开发决定：传入明确的接口清单，或者用 Select 从路由表里按过滤条件挑选。
// 同一个组织的 C 端、B 端服务可以登记到同一个域的不同模块，互不覆盖。
// 权限配置：模型选 rbac-dom，资源类型选「接口」，资源是路径、动作是方法；中间件按 keyMatch2 + 方法判定。
package api

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/magic-lib/go-plat-auth/sdk/client"
)

// ErrEmptyModule 表示登记时没有传模块名。
var ErrEmptyModule = errors.New("api: module is required")

// Registrar 登记接口，*client.Client 实现了它。
type Registrar interface {
	RegisterApiItems(ctx context.Context, domain string, module string, items []client.ApiItem) (int, error)
}

// Item 是要登记的一个接口。Path 用路由模板（如 /api/credit/:id），Name 是给管理员看的中文说明。
type Item struct {
	Method string
	Path   string
	Name   string
}

// Route 是路由表里的一项，只有方法和路径；gin 的 engine.Routes() 等可以直接转换过来。
type Route struct {
	Method string
	Path   string
}

// Register 把 items 登记到 Casdoor 的 domain 域 module 模块，替换该模块上次登记的接口，返回登记的数量。
// module 必填；手工添加的同一接口保留（以手工的为准）。一般在服务启动时调用一次。
func Register(ctx context.Context, r Registrar, domain string, module string, items []Item) (int, error) {
	if r == nil {
		return 0, errors.New("api: registrar is required")
	}
	if strings.TrimSpace(module) == "" {
		return 0, ErrEmptyModule
	}
	list, err := toClientItems(items)
	if err != nil {
		return 0, err
	}
	n, err := r.RegisterApiItems(ctx, domain, module, list)
	if err != nil {
		return 0, fmt.Errorf("api: register: %w", err)
	}
	return n, nil
}

func toClientItems(items []Item) ([]client.ApiItem, error) {
	list := make([]client.ApiItem, 0, len(items))
	seen := map[string]bool{}
	for _, it := range items {
		method := strings.ToUpper(strings.TrimSpace(it.Method))
		path := strings.TrimSpace(it.Path)
		if method == "" || !strings.HasPrefix(path, "/") {
			return nil, fmt.Errorf("api: invalid item %q %q", it.Method, it.Path)
		}
		key := method + " " + path
		if seen[key] {
			return nil, fmt.Errorf("api: duplicated item %s", key)
		}
		seen[key] = true
		list = append(list, client.ApiItem{Method: method, Path: path, Name: it.Name})
	}
	return list, nil
}

// Select 从路由表 routes 里挑出 keep 返回 true 的接口，按原顺序转成登记用的 Item；
// names 以「方法 路径」（如 "GET /api/credit/list"）为键补上名称，没有的名称留空（界面上显示路径）。
// keep 为 nil 时保留全部；同一接口出现多次只保留第一次。
func Select(routes []Route, keep func(Route) bool, names map[string]string) []Item {
	items := make([]Item, 0, len(routes))
	seen := map[string]bool{}
	for _, r := range routes {
		if keep != nil && !keep(r) {
			continue
		}
		key := strings.ToUpper(r.Method) + " " + r.Path
		if seen[key] {
			continue
		}
		seen[key] = true
		items = append(items, Item{Method: strings.ToUpper(r.Method), Path: r.Path, Name: names[key]})
	}
	return items
}

// PathPrefix 返回一个过滤条件：只保留路径以 prefixes 之一开头的路由，可直接传给 Select。
func PathPrefix(prefixes ...string) func(Route) bool {
	return func(r Route) bool {
		for _, p := range prefixes {
			if strings.HasPrefix(r.Path, p) {
				return true
			}
		}
		return false
	}
}
