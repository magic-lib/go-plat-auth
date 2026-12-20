// Package menu 按人或角色过滤业务系统的菜单树。
//
// 菜单树（编码、名称、路由、子菜单）由业务系统自己维护；Casdoor 里只配置「哪个角色能看哪个编码」，
// 建议用单独的域（如 credit-menu）和 rbac-dom-code 模型。规则：
//   - 授权父菜单等于授权整棵子树；
//   - 拒绝优先：某个编码被拒绝，它和它的子树都不可见（对该主体而言）；
//   - 只授权了子菜单时，父菜单作为容器显示（Granted 为 false）；
//   - 传入多个主体（例如用户本人和若干角色）时，任一主体有权限即可见。
package menu

import (
	"errors"
	"fmt"

	"github.com/magic-lib/go-plat-auth/sdk/enforcer"
)

// DefaultAction 是菜单权限默认使用的动作。
const DefaultAction = "view"

// ErrEmptyCode 表示菜单树里有节点没有填编码。
var ErrEmptyCode = errors.New("menu: item code is empty")

// Decider 提供三态判定，*enforcer.Enforcer 实现了它。
type Decider interface {
	DecideSubject(s enforcer.Subject, obj string, act string) (enforcer.Decision, error)
}

// Item 是菜单节点。Extra 用来放业务系统自己的字段（排序、类型等），过滤时原样带回。
type Item struct {
	Code     string         `json:"code"`
	Name     string         `json:"name"`
	Path     string         `json:"path,omitempty"`
	Icon     string         `json:"icon,omitempty"`
	Extra    map[string]any `json:"extra,omitempty"`
	Children []*Item        `json:"children,omitempty"`

	// Granted 只在过滤结果里有意义：true 表示本节点有权限，false 表示只是因为子菜单可见而显示的容器。
	Granted bool `json:"granted"`
}

// Options 是过滤选项。
type Options struct {
	Action string // 判定用的动作，默认 view
}

// Result 是过滤结果。
type Result struct {
	Tree  []*Item  // 可见的菜单树（复制出来的新节点，不修改传入的树）
	Codes []string // 有权限的编码（不含只做容器的父菜单），按树的先序排列，可用于按钮权限
}

// Filter 按 subjects 过滤菜单树。subjects 为空时结果为空。
func Filter(d Decider, subjects []enforcer.Subject, tree []*Item, opts Options) (*Result, error) {
	if d == nil {
		return nil, errors.New("menu: decider is required")
	}
	if opts.Action == "" {
		opts.Action = DefaultAction
	}
	f := &filter{d: d, subjects: subjects, act: opts.Action}
	inherited := make([]enforcer.Decision, len(subjects))
	out, err := f.walk(tree, inherited)
	if err != nil {
		return nil, err
	}
	return &Result{Tree: out, Codes: f.codes}, nil
}

type filter struct {
	d        Decider
	subjects []enforcer.Subject
	act      string
	codes    []string
}

// walk 中 inherited[i] 是第 i 个主体从祖先继承下来的结果（只会是 None、Allow 或 Deny）。
func (f *filter) walk(items []*Item, inherited []enforcer.Decision) ([]*Item, error) {
	var out []*Item
	for _, it := range items {
		if it == nil {
			continue
		}
		if it.Code == "" {
			return nil, fmt.Errorf("%w (name: %q)", ErrEmptyCode, it.Name)
		}
		eff := make([]enforcer.Decision, len(f.subjects))
		granted := false
		for i, s := range f.subjects {
			own, err := f.d.DecideSubject(s, it.Code, f.act)
			if err != nil {
				return nil, fmt.Errorf("menu: decide %q: %w", it.Code, err)
			}
			eff[i] = effective(inherited[i], own)
			if eff[i] == enforcer.DecisionAllow {
				granted = true
			}
		}
		if granted {
			f.codes = append(f.codes, it.Code)
		}
		children, err := f.walk(it.Children, eff)
		if err != nil {
			return nil, err
		}
		if granted || len(children) > 0 {
			c := *it
			c.Children = children
			c.Granted = granted
			out = append(out, &c)
		}
	}
	return out, nil
}

// effective 合并祖先继承的结果和本节点自身的结果：拒绝优先，其次允许。
func effective(inherited, own enforcer.Decision) enforcer.Decision {
	if inherited == enforcer.DecisionDeny || own == enforcer.DecisionDeny {
		return enforcer.DecisionDeny
	}
	if inherited == enforcer.DecisionAllow || own == enforcer.DecisionAllow {
		return enforcer.DecisionAllow
	}
	return enforcer.DecisionNone
}
