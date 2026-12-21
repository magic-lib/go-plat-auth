package menu

import (
	"context"
	"errors"
	"fmt"

	"github.com/magic-lib/go-plat-auth/sdk/client"
)

// Registrar 登记菜单编码，*client.Client 实现了它。
type Registrar interface {
	RegisterMenuItems(ctx context.Context, domain string, items []client.MenuItem) (int, error)
}

// Register 把业务系统的菜单树登记到 Casdoor 的 domain 域，Casdoor 权限页的「菜单」资源类型据此提供下拉选择。
// 只替换本系统上次登记的：树里没有的编码会从登记中删除（已配置的权限不受影响，界面上标为「已失效」）；
// 管理员在「菜单资源」页手工添加的编码不受影响，树里有同名编码时跳过，以手工的为准。
// 一般在服务启动时调用一次；返回登记的数量。
func Register(ctx context.Context, r Registrar, domain string, tree []*Item) (int, error) {
	if r == nil {
		return 0, errors.New("menu: registrar is required")
	}
	items, err := Flatten(tree)
	if err != nil {
		return 0, err
	}
	n, err := r.RegisterMenuItems(ctx, domain, items)
	if err != nil {
		return 0, fmt.Errorf("menu: register: %w", err)
	}
	return n, nil
}

// Flatten 按先序把菜单树展开为登记用的列表，子节点带上父编码。
func Flatten(tree []*Item) ([]client.MenuItem, error) {
	items := []client.MenuItem{}
	var walk func(nodes []*Item, parent string) error
	walk = func(nodes []*Item, parent string) error {
		for _, it := range nodes {
			if it == nil {
				continue
			}
			if it.Code == "" {
				return fmt.Errorf("%w (name: %q)", ErrEmptyCode, it.Name)
			}
			items = append(items, client.MenuItem{Code: it.Code, Name: it.Name, ParentCode: parent})
			if err := walk(it.Children, it.Code); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(tree, ""); err != nil {
		return nil, err
	}
	return items, nil
}
