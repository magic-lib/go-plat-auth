package menu

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/magic-lib/go-plat-auth/sdk/client"
	"github.com/magic-lib/go-plat-auth/sdk/enforcer"
)

const codeModel = `[request_definition]
r = sub, dom, obj, act

[policy_definition]
p = sub, dom, obj, act, eft, id

[role_definition]
g = _, _, _

[policy_effect]
e = some(where (p.eft == allow)) && !some(where (p.eft == deny))

[matchers]
m = g(r.sub, p.sub, r.dom) && r.dom == p.dom && (r.obj == p.obj || p.obj == "*") && (r.act == p.act || p.act == "*")`

type staticSource struct{ p *client.PermissionPolicies }

func (s staticSource) GetPermissionPolicies(context.Context, string, string) (*client.PermissionPolicies, error) {
	return s.p, nil
}

func newEnforcer(t *testing.T) *enforcer.Enforcer {
	t.Helper()
	const dom = "credit-menu"
	rule := func(role, code, eft string) []string {
		return []string{"role:zamloan/" + role, dom, code, "view", eft, "zamloan/p-" + role}
	}
	p := &client.PermissionPolicies{
		ModelText: codeModel,
		Policies: [][]string{
			rule("auditor", "menu:credit", "allow"),
			rule("auditor", "menu:credit:export", "deny"),
			rule("leader", "menu:credit:export", "allow"),
			rule("order_viewer", "menu:order:list", "allow"),
			rule("sys_admin", "menu:sys:user:add", "allow"),
		},
		GroupingPolicies: [][]string{
			{"zamloan/alice", "role:zamloan/auditor", dom},
			{"role:zamloan/leader", "role:zamloan/auditor", dom},
			{"zamloan/bob", "role:zamloan/order_viewer", dom},
		},
		Version: "v1",
	}
	e, err := enforcer.New(staticSource{p}, enforcer.Config{Domain: dom})
	if err != nil {
		t.Fatal(err)
	}
	if err := e.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	return e
}

func sampleTree() []*Item {
	return []*Item{
		{Code: "menu:credit", Name: "信审", Path: "/credit", Children: []*Item{
			{Code: "menu:credit:list", Name: "信审列表", Path: "/credit/list"},
			{Code: "menu:credit:export", Name: "导出"},
			{Code: "btn:credit:approve", Name: "审批按钮", Extra: map[string]any{"type": "button"}},
		}},
		{Code: "menu:order", Name: "订单", Children: []*Item{
			{Code: "menu:order:list", Name: "订单列表"},
			{Code: "menu:order:refund", Name: "退款"},
		}},
		{Code: "menu:sys", Name: "系统", Children: []*Item{
			{Code: "menu:sys:user", Name: "用户", Children: []*Item{
				{Code: "menu:sys:user:add", Name: "新增用户"},
			}},
		}},
	}
}

// shape 把结果树转成「编码(granted)」的嵌套切片，便于比较
func shape(items []*Item) []any {
	var out []any
	for _, it := range items {
		s := it.Code
		if !it.Granted {
			s += "(容器)"
		}
		if len(it.Children) > 0 {
			out = append(out, []any{s, shape(it.Children)})
		} else {
			out = append(out, s)
		}
	}
	return out
}

func sub(name string) enforcer.Subject { return enforcer.Subject{Organization: "zamloan", Name: name} }

func role(name string) enforcer.Subject {
	return enforcer.Subject{Organization: "zamloan", Name: name, Kind: enforcer.KindRole}
}

func TestFilter(t *testing.T) {
	e := newEnforcer(t)
	cases := []struct {
		name      string
		subjects  []enforcer.Subject
		wantTree  []any
		wantCodes []string
	}{
		{
			name:      "授权父菜单等于授权子树，被拒绝的子菜单去掉",
			subjects:  []enforcer.Subject{sub("alice")},
			wantTree:  []any{[]any{"menu:credit", []any{"menu:credit:list", "btn:credit:approve"}}},
			wantCodes: []string{"menu:credit", "menu:credit:list", "btn:credit:approve"},
		},
		{
			name:      "子角色继承的拒绝优先于自身的允许",
			subjects:  []enforcer.Subject{role("leader")},
			wantTree:  []any{[]any{"menu:credit", []any{"menu:credit:list", "btn:credit:approve"}}},
			wantCodes: []string{"menu:credit", "menu:credit:list", "btn:credit:approve"},
		},
		{
			name:      "只授权子菜单，父菜单作为容器显示",
			subjects:  []enforcer.Subject{sub("bob")},
			wantTree:  []any{[]any{"menu:order(容器)", []any{"menu:order:list"}}},
			wantCodes: []string{"menu:order:list"},
		},
		{
			name:      "多级容器，按角色查询",
			subjects:  []enforcer.Subject{role("sys_admin")},
			wantTree:  []any{[]any{"menu:sys(容器)", []any{[]any{"menu:sys:user(容器)", []any{"menu:sys:user:add"}}}}},
			wantCodes: []string{"menu:sys:user:add"},
		},
		{
			name:     "多个主体取并集",
			subjects: []enforcer.Subject{sub("alice"), role("order_viewer")},
			wantTree: []any{
				[]any{"menu:credit", []any{"menu:credit:list", "btn:credit:approve"}},
				[]any{"menu:order(容器)", []any{"menu:order:list"}},
			},
			wantCodes: []string{"menu:credit", "menu:credit:list", "btn:credit:approve", "menu:order:list"},
		},
		{name: "无权限用户", subjects: []enforcer.Subject{sub("nobody")}},
		{name: "没有主体", subjects: nil},
	}
	for _, c := range cases {
		res, err := Filter(e, c.subjects, sampleTree(), Options{})
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got := shape(res.Tree); !reflect.DeepEqual(got, c.wantTree) {
			t.Errorf("%s: tree = %v, want %v", c.name, got, c.wantTree)
		}
		if !reflect.DeepEqual(res.Codes, c.wantCodes) {
			t.Errorf("%s: codes = %v, want %v", c.name, res.Codes, c.wantCodes)
		}
	}
}

func TestFilterKeepsFieldsAndInput(t *testing.T) {
	e := newEnforcer(t)
	tree := sampleTree()
	res, err := Filter(e, []enforcer.Subject{sub("alice")}, tree, Options{})
	if err != nil {
		t.Fatal(err)
	}
	credit := res.Tree[0]
	if credit.Name != "信审" || credit.Path != "/credit" || credit.Children[1].Extra["type"] != "button" {
		t.Errorf("字段没有原样带回: %+v", credit)
	}
	if len(tree[0].Children) != 3 || tree[0].Granted {
		t.Error("不应修改传入的树")
	}
}

type fakeDecider struct {
	rules map[string]enforcer.Decision // key: 主体名|编码|动作
	err   error
}

func (f fakeDecider) DecideSubject(s enforcer.Subject, obj string, act string) (enforcer.Decision, error) {
	if f.err != nil {
		return enforcer.DecisionNone, f.err
	}
	return f.rules[s.Name+"|"+obj+"|"+act], nil
}

func TestFilterDenyIsPerSubject(t *testing.T) {
	// x 拒绝整个订单菜单，order_viewer 允许订单列表：同时传入时订单列表仍可见
	d := fakeDecider{rules: map[string]enforcer.Decision{
		"x|menu:order|view":                 enforcer.DecisionDeny,
		"x|menu:order:list|view":            enforcer.DecisionAllow,
		"order_viewer|menu:order:list|view": enforcer.DecisionAllow,
	}}
	res, err := Filter(d, []enforcer.Subject{sub("x")}, sampleTree(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Tree) != 0 {
		t.Errorf("父菜单被拒绝时子树都不可见，实际 %v", shape(res.Tree))
	}
	res, err = Filter(d, []enforcer.Subject{sub("x"), sub("order_viewer")}, sampleTree(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := shape(res.Tree); !reflect.DeepEqual(got, []any{[]any{"menu:order(容器)", []any{"menu:order:list"}}}) {
		t.Errorf("tree = %v", got)
	}
}

func TestFilterAction(t *testing.T) {
	d := fakeDecider{rules: map[string]enforcer.Decision{"u|menu:order:list|show": enforcer.DecisionAllow}}
	res, err := Filter(d, []enforcer.Subject{sub("u")}, sampleTree(), Options{Action: "show"})
	if err != nil || !reflect.DeepEqual(res.Codes, []string{"menu:order:list"}) {
		t.Errorf("自定义动作: %v, %v", res, err)
	}
	res, _ = Filter(d, []enforcer.Subject{sub("u")}, sampleTree(), Options{})
	if len(res.Codes) != 0 {
		t.Errorf("默认动作应为 view，实际 codes=%v", res.Codes)
	}
}

func TestFilterErrors(t *testing.T) {
	if _, err := Filter(nil, nil, sampleTree(), Options{}); err == nil {
		t.Error("decider 为空应报错")
	}
	bad := []*Item{{Code: "menu:a", Children: []*Item{{Name: "没编码"}}}}
	if _, err := Filter(fakeDecider{}, []enforcer.Subject{sub("u")}, bad, Options{}); !errors.Is(err, ErrEmptyCode) {
		t.Errorf("空编码应返回 ErrEmptyCode，实际 %v", err)
	}
	boom := errors.New("boom")
	if _, err := Filter(fakeDecider{err: boom}, []enforcer.Subject{sub("u")}, sampleTree(), Options{}); !errors.Is(err, boom) {
		t.Errorf("判定错误应透传，实际 %v", err)
	}
	e, _ := enforcer.New(staticSource{}, enforcer.Config{Domain: "credit-menu"})
	if _, err := Filter(e, []enforcer.Subject{sub("u")}, sampleTree(), Options{}); !errors.Is(err, enforcer.ErrNotLoaded) {
		t.Errorf("未加载应返回 ErrNotLoaded，实际 %v", err)
	}
	if _, err := Filter(e, []enforcer.Subject{{Organization: "zamloan"}}, sampleTree(), Options{}); !errors.Is(err, enforcer.ErrInvalidSubject) {
		t.Errorf("非法主体应报错，实际 %v", err)
	}
}
