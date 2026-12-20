package enforcer

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/magic-lib/go-plat-auth/sdk/client"
)

// testModel 与 Casdoor 导出的模型一致：policy_definition 已补齐到 6 列。
const testModel = `[request_definition]
r = sub, dom, obj, act

[policy_definition]
p = sub, dom, obj, act, eft, permissionId

[role_definition]
g = _, _, _

[policy_effect]
e = some(where (p.eft == allow)) && !some(where (p.eft == deny))

[matchers]
m = g(r.sub, p.sub, r.dom) && r.dom == p.dom && keyMatch2(r.obj, p.obj) && (r.act == p.act || p.act == "*")`

type fakeSource struct {
	mu       sync.Mutex
	policies *client.PermissionPolicies
	err      error
	calls    int
	versions []string
}

func (f *fakeSource) GetPermissionPolicies(_ context.Context, domain string, version string) (*client.PermissionPolicies, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	f.versions = append(f.versions, version)
	if f.err != nil {
		return nil, f.err
	}
	p := *f.policies
	p.Domain = domain
	if version != "" && version == p.Version {
		return &client.PermissionPolicies{Version: p.Version, NotModified: true}, nil
	}
	return &p, nil
}

func (f *fakeSource) set(p *client.PermissionPolicies, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.policies, f.err = p, err
}

func (f *fakeSource) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

func creditPolicies(version string, members ...string) *client.PermissionPolicies {
	g := [][]string{{"role:zamloan/credit_leader", "role:zamloan/credit_auditor", "credit"}}
	for _, m := range members {
		g = append(g, []string{m, "role:zamloan/credit_auditor", "credit"})
	}
	return &client.PermissionPolicies{
		ModelText:        testModel,
		Policies:         [][]string{{"role:zamloan/credit_auditor", "credit", "/api/credit/*", "GET", "allow", "zamloan/perm-credit"}},
		GroupingPolicies: g,
		Version:          version,
	}
}

func mustEnforce(t *testing.T, e *Enforcer, sub, obj, act string, want bool) {
	t.Helper()
	got, err := e.Enforce(sub, obj, act)
	if err != nil {
		t.Fatalf("Enforce(%s, %s, %s) error: %v", sub, obj, act, err)
	}
	if got != want {
		t.Fatalf("Enforce(%s, %s, %s) = %v, want %v", sub, obj, act, got, want)
	}
}

func TestNewValidates(t *testing.T) {
	if _, err := New(nil, Config{Domain: "credit"}); err == nil {
		t.Fatal("nil source should fail")
	}
	if _, err := New(&fakeSource{}, Config{}); err == nil {
		t.Fatal("empty domain should fail")
	}
}

func TestEnforceBeforeLoad(t *testing.T) {
	e, _ := New(&fakeSource{}, Config{Domain: "credit"})
	ok, err := e.Enforce("zamloan/alice", "/api/credit/order", "GET")
	if ok || !errors.Is(err, ErrNotLoaded) {
		t.Fatalf("Enforce before load = %v, %v; want false, ErrNotLoaded", ok, err)
	}
}

func TestLoadAndEnforce(t *testing.T) {
	src := &fakeSource{policies: creditPolicies("v1", "zamloan/alice", "zamloan/carol")}
	src.policies.GroupingPolicies = append(src.policies.GroupingPolicies, []string{"zamloan/dave", "role:zamloan/credit_leader", "credit"})
	e, _ := New(src, Config{Domain: "credit"})
	if err := e.Load(context.Background()); err != nil {
		t.Fatal(err)
	}

	mustEnforce(t, e, "zamloan/alice", "/api/credit/order", "GET", true)
	mustEnforce(t, e, "zamloan/alice", "/api/credit/order", "POST", false)
	mustEnforce(t, e, "zamloan/alice", "/api/manager/user", "GET", false)
	mustEnforce(t, e, "zamloan/dave", "/api/credit/order", "GET", true) // 子角色继承
	mustEnforce(t, e, "zamloan/bob", "/api/credit/order", "GET", false)
	if e.Version() != "v1" || e.LoadedAt().IsZero() {
		t.Fatalf("version = %q, loadedAt = %v", e.Version(), e.LoadedAt())
	}
}

func TestLoadNotModifiedKeepsPolicies(t *testing.T) {
	src := &fakeSource{policies: creditPolicies("v1", "zamloan/alice")}
	e, _ := New(src, Config{Domain: "credit"})
	if err := e.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := e.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	if src.versions[1] != "v1" {
		t.Fatalf("second load should send version v1, sent %q", src.versions[1])
	}
	mustEnforce(t, e, "zamloan/alice", "/api/credit/order", "GET", true)
}

func TestLoadFailureKeepsOldPolicies(t *testing.T) {
	src := &fakeSource{policies: creditPolicies("v1", "zamloan/alice")}
	e, _ := New(src, Config{Domain: "credit"})
	if err := e.Load(context.Background()); err != nil {
		t.Fatal(err)
	}

	src.set(nil, errors.New("casdoor down"))
	if err := e.Load(context.Background()); err == nil {
		t.Fatal("load should fail")
	}
	mustEnforce(t, e, "zamloan/alice", "/api/credit/order", "GET", true)

	bad := creditPolicies("v2")
	bad.ModelText = "not a model"
	src.set(bad, nil)
	if err := e.Load(context.Background()); err == nil {
		t.Fatal("bad model should fail")
	}
	if e.Version() != "v1" {
		t.Fatalf("version = %q, want v1", e.Version())
	}
}

func TestEmptyPolicies(t *testing.T) {
	src := &fakeSource{policies: &client.PermissionPolicies{ModelText: testModel, Version: "empty"}}
	e, _ := New(src, Config{Domain: "credit"})
	if err := e.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	mustEnforce(t, e, "zamloan/alice", "/api/credit/order", "GET", false)
}

func TestNotifyReloads(t *testing.T) {
	src := &fakeSource{policies: creditPolicies("v1")}
	var errs []error
	var errMu sync.Mutex
	e, _ := New(src, Config{Domain: "credit", RefreshInterval: time.Hour, OnError: func(err error) {
		errMu.Lock()
		errs = append(errs, err)
		errMu.Unlock()
	}})
	if err := e.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	mustEnforce(t, e, "zamloan/alice", "/api/credit/order", "GET", false)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	e.Start(ctx)

	src.set(creditPolicies("v2", "zamloan/alice"), nil)
	e.Notify()
	e.Notify() // 重复通知不阻塞

	deadline := time.Now().Add(2 * time.Second)
	for e.Version() != "v2" {
		if time.Now().After(deadline) {
			t.Fatal("notify did not reload")
		}
		time.Sleep(5 * time.Millisecond)
	}
	mustEnforce(t, e, "zamloan/alice", "/api/credit/order", "GET", true)

	errMu.Lock()
	defer errMu.Unlock()
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}

func TestPeriodicRefreshAndStop(t *testing.T) {
	src := &fakeSource{policies: creditPolicies("v1")}
	e, _ := New(src, Config{Domain: "credit", RefreshInterval: 10 * time.Millisecond})
	ctx, cancel := context.WithCancel(context.Background())
	e.Start(ctx)

	deadline := time.Now().Add(2 * time.Second)
	for src.callCount() < 3 {
		if time.Now().After(deadline) {
			t.Fatal("periodic refresh did not run")
		}
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	time.Sleep(30 * time.Millisecond)
	n := src.callCount()
	time.Sleep(50 * time.Millisecond)
	if src.callCount() != n {
		t.Fatal("refresh should stop after context cancel")
	}
}
