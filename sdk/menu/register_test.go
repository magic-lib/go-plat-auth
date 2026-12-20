package menu

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/magic-lib/go-plat-auth/sdk/client"
)

type fakeRegistrar struct {
	domain string
	items  []client.MenuItem
	err    error
}

func (f *fakeRegistrar) RegisterMenuItems(_ context.Context, domain string, items []client.MenuItem) (int, error) {
	f.domain, f.items = domain, items
	return len(items), f.err
}

func TestRegister(t *testing.T) {
	r := &fakeRegistrar{}
	n, err := Register(context.Background(), r, "credit-menu", sampleTree())
	if err != nil || n != 10 {
		t.Fatalf("got %d, %v", n, err)
	}
	if r.domain != "credit-menu" {
		t.Errorf("domain = %q", r.domain)
	}
	want := []client.MenuItem{
		{Code: "menu:credit", Name: "信审"},
		{Code: "menu:credit:list", Name: "信审列表", ParentCode: "menu:credit"},
		{Code: "menu:credit:export", Name: "导出", ParentCode: "menu:credit"},
		{Code: "btn:credit:approve", Name: "审批按钮", ParentCode: "menu:credit"},
		{Code: "menu:order", Name: "订单"},
		{Code: "menu:order:list", Name: "订单列表", ParentCode: "menu:order"},
		{Code: "menu:order:refund", Name: "退款", ParentCode: "menu:order"},
		{Code: "menu:sys", Name: "系统"},
		{Code: "menu:sys:user", Name: "用户", ParentCode: "menu:sys"},
		{Code: "menu:sys:user:add", Name: "新增用户", ParentCode: "menu:sys:user"},
	}
	if !reflect.DeepEqual(r.items, want) {
		t.Errorf("items = %+v", r.items)
	}
}

func TestRegisterErrors(t *testing.T) {
	if _, err := Register(context.Background(), nil, "d", sampleTree()); err == nil {
		t.Error("nil registrar should fail")
	}
	bad := []*Item{{Code: "menu:a", Children: []*Item{{Name: "没编码"}}}}
	if _, err := Register(context.Background(), &fakeRegistrar{}, "d", bad); !errors.Is(err, ErrEmptyCode) {
		t.Errorf("got %v", err)
	}
	boom := errors.New("boom")
	if _, err := Register(context.Background(), &fakeRegistrar{err: boom}, "d", sampleTree()); !errors.Is(err, boom) {
		t.Errorf("got %v", err)
	}
	items, err := Flatten(nil)
	if err != nil || items == nil || len(items) != 0 {
		t.Errorf("empty tree should flatten to an empty list: %v, %v", items, err)
	}
}
