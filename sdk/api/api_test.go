package api

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/magic-lib/go-plat-auth/sdk/client"
)

type fakeRegistrar struct {
	domain, module string
	items          []client.ApiItem
	err            error
}

func (f *fakeRegistrar) RegisterApiItems(_ context.Context, domain string, module string, items []client.ApiItem) (int, error) {
	f.domain, f.module, f.items = domain, module, items
	return len(items), f.err
}

func TestRegister(t *testing.T) {
	r := &fakeRegistrar{}
	n, err := Register(context.Background(), r, "credit", "信审", []Item{
		{Method: "get", Path: "/api/credit/list", Name: "信审列表"},
		{Method: "POST", Path: " /api/credit/:id/approve ", Name: "审批"},
	})
	if err != nil || n != 2 {
		t.Fatalf("got %d, %v", n, err)
	}
	want := []client.ApiItem{
		{Method: "GET", Path: "/api/credit/list", Name: "信审列表"},
		{Method: "POST", Path: "/api/credit/:id/approve", Name: "审批"},
	}
	if r.domain != "credit" || r.module != "信审" || !reflect.DeepEqual(r.items, want) {
		t.Errorf("got %q %q %+v", r.domain, r.module, r.items)
	}
}

func TestRegisterErrors(t *testing.T) {
	ctx := context.Background()
	if _, err := Register(ctx, &fakeRegistrar{}, "credit", " ", nil); !errors.Is(err, ErrEmptyModule) {
		t.Errorf("empty module: %v", err)
	}
	if _, err := Register(ctx, nil, "credit", "m", nil); err == nil {
		t.Error("nil registrar should fail")
	}
	if _, err := Register(ctx, &fakeRegistrar{}, "credit", "m", []Item{{Method: "GET", Path: "api"}}); err == nil {
		t.Error("path without / should fail")
	}
	if _, err := Register(ctx, &fakeRegistrar{}, "credit", "m", []Item{{Method: "GET", Path: "/a"}, {Method: "get", Path: "/a"}}); err == nil {
		t.Error("duplicated item should fail")
	}
	boom := errors.New("boom")
	if _, err := Register(ctx, &fakeRegistrar{err: boom}, "credit", "m", nil); !errors.Is(err, boom) {
		t.Errorf("registrar error not wrapped: %v", err)
	}
}

func TestSelect(t *testing.T) {
	routes := []Route{
		{Method: "GET", Path: "/admin/credit/list"},
		{Method: "POST", Path: "/admin/credit/:id/approve"},
		{Method: "GET", Path: "/app/credit/apply"},
		{Method: "GET", Path: "/admin/credit/list"},
		{Method: "GET", Path: "/health"},
	}
	got := Select(routes, PathPrefix("/admin/"), map[string]string{"GET /admin/credit/list": "信审列表"})
	want := []Item{
		{Method: "GET", Path: "/admin/credit/list", Name: "信审列表"},
		{Method: "POST", Path: "/admin/credit/:id/approve"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
	if all := Select(routes, nil, nil); len(all) != 4 {
		t.Errorf("nil keep should keep all distinct routes, got %d", len(all))
	}
}
