package enforcer

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestSubjectID(t *testing.T) {
	id, err := Subject{Organization: "zamloan", Name: "alice"}.ID()
	if err != nil || id != "zamloan/alice" {
		t.Fatalf("ID() = %q, %v", id, err)
	}
	id, err = Subject{Organization: "zamloan", Name: "credit_auditor", Kind: KindRole}.ID()
	if err != nil || id != "role:zamloan/credit_auditor" {
		t.Fatalf("role ID() = %q, %v", id, err)
	}
	id, err = Subject{Organization: "zamloan", Env: "test", Name: "alice"}.ID()
	if err != nil || id != "zamloan-test/alice" {
		t.Fatalf("env ID() = %q, %v", id, err)
	}
	id, err = Subject{Organization: "zamloan", Env: "pro", Name: "credit_auditor", Kind: KindRole}.ID()
	if err != nil || id != "role:zamloan-pro/credit_auditor" {
		t.Fatalf("env role ID() = %q, %v", id, err)
	}
	if KindUser.String() != "user" || KindRole.String() != "role" || Kind(9).String() != "kind(9)" {
		t.Error("Kind.String 不符合预期")
	}

	bad := []Subject{
		{Organization: "", Name: "alice"},
		{Organization: "zamloan", Name: ""},
		{Organization: "zamloan/", Name: "alice"},
		{Organization: "zamloan", Name: "zamloan/alice"},
		{Organization: "zamloan", Name: " alice"},
		{Organization: "zamloan ", Name: "alice"},
		{Organization: "zamloan", Name: "alice", Kind: Kind(9)},
		{Organization: "zamloan", Env: "te/st", Name: "alice"},
		{Organization: "zamloan", Env: " test", Name: "alice"},
	}
	for _, s := range bad {
		if _, err := s.ID(); !errors.Is(err, ErrInvalidSubject) {
			t.Fatalf("%+v: want ErrInvalidSubject, got %v", s, err)
		}
	}
}

func TestEnforceSubjectAndAny(t *testing.T) {
	e, _ := New(&fakeSource{policies: creditPolicies("v1", "zamloan/alice")}, Config{Domain: "credit"})
	if err := e.Load(context.Background()); err != nil {
		t.Fatal(err)
	}

	user := func(name string) Subject { return Subject{Organization: "zamloan", Name: name} }
	role := func(name string) Subject { return Subject{Organization: "zamloan", Name: name, Kind: KindRole} }

	cases := []struct {
		name string
		s    Subject
		act  string
		want bool
	}{
		{"用户允许", user("alice"), "GET", true},
		{"用户无权限的方法", user("alice"), "POST", false},
		{"其他用户", user("bob"), "GET", false},
		{"角色", role("credit_auditor"), "GET", true},
		{"子角色继承", role("credit_leader"), "GET", true},
		{"与角色同名的用户不会获得角色权限", user("credit_auditor"), "GET", false},
		{"不存在的角色", role("alice"), "GET", false},
		{"其他组织同名用户", Subject{Organization: "other", Name: "alice"}, "GET", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := e.EnforceSubject(c.s, "/api/credit/order", c.act)
			if err != nil || got != c.want {
				t.Fatalf("EnforceSubject(%+v) = %v, %v; want %v", c.s, got, err, c.want)
			}
		})
	}

	if ok, err := e.EnforceSubject(Subject{Organization: "zamloan", Name: "zamloan/alice"}, "/api/credit/order", "GET"); ok || !errors.Is(err, ErrInvalidSubject) {
		t.Fatalf("invalid subject = %v, %v", ok, err)
	}

	roles := []Subject{role("manager_admin"), role("credit_leader")}
	if ok, err := e.EnforceAny(roles, "/api/credit/order", "GET"); err != nil || !ok {
		t.Fatalf("EnforceAny = %v, %v; want true", ok, err)
	}
	if ok, err := e.EnforceAny([]Subject{role("manager_admin")}, "/api/credit/order", "GET"); err != nil || ok {
		t.Fatalf("EnforceAny = %v, %v; want false", ok, err)
	}
	if ok, err := e.EnforceAny(nil, "/api/credit/order", "GET"); err != nil || ok {
		t.Fatalf("EnforceAny(nil) = %v, %v; want false", ok, err)
	}
	if _, err := e.EnforceAny([]Subject{{Organization: "zamloan"}}, "/api/credit/order", "GET"); !errors.Is(err, ErrInvalidSubject) {
		t.Fatalf("want ErrInvalidSubject, got %v", err)
	}

	notLoaded, _ := New(&fakeSource{}, Config{Domain: "credit"})
	if _, err := notLoaded.EnforceSubject(user("alice"), "/api/credit/order", "GET"); !errors.Is(err, ErrNotLoaded) {
		t.Fatalf("want ErrNotLoaded, got %v", err)
	}
}

func TestSubjectOrganizationMismatch(t *testing.T) {
	p := creditPolicies("v1", "zamloan-test/alice")
	p.Owner = "zamloan-test"
	for i, rule := range p.Policies {
		p.Policies[i][0] = strings.Replace(rule[0], "zamloan/", "zamloan-test/", 1)
	}
	for i, rule := range p.GroupingPolicies {
		for j := 0; j < 2; j++ {
			p.GroupingPolicies[i][j] = strings.Replace(rule[j], "zamloan/", "zamloan-test/", 1)
		}
	}
	e, _ := New(&fakeSource{policies: p}, Config{Domain: "credit"})
	if err := e.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	if e.Organization() != "zamloan-test" {
		t.Fatalf("Organization() = %q", e.Organization())
	}

	ok, err := e.EnforceSubject(Subject{Organization: "zamloan", Env: "test", Name: "alice"}, "/api/credit/order", "GET")
	if err != nil || !ok {
		t.Fatalf("same env = %v, %v; want true", ok, err)
	}
	ok, err = e.EnforceSubject(Subject{Organization: "zamloan", Env: "test", Name: "credit_auditor", Kind: KindRole}, "/api/credit/order", "GET")
	if err != nil || !ok {
		t.Fatalf("same env role = %v, %v; want true", ok, err)
	}
	for _, s := range []Subject{
		{Organization: "zamloan", Env: "pro", Name: "alice"},
		{Organization: "zamloan", Name: "alice"},
	} {
		if ok, err := e.EnforceSubject(s, "/api/credit/order", "GET"); ok || !errors.Is(err, ErrOrganizationMismatch) {
			t.Errorf("%+v: got %v, %v; want ErrOrganizationMismatch", s, ok, err)
		}
		if d, err := e.DecideSubject(s, "/api/credit/order", "GET"); d != DecisionNone || !errors.Is(err, ErrOrganizationMismatch) {
			t.Errorf("%+v: Decide got %v, %v; want ErrOrganizationMismatch", s, d, err)
		}
	}
}

func TestLoginOrganizations(t *testing.T) {
	// 账号共享：角色和权限在 zamloan-test，成员是登录组织 zamloan、hr 的用户；导出里带上登录组织（按申请顺序）
	p := creditPolicies("v1", "zamloan/bob", "hr/carol", "hr/bob")
	p.Owner = "zamloan-test"
	p.LoginOrganizations = []string{"zamloan", "hr"}
	for i, rule := range p.Policies {
		p.Policies[i][0] = strings.Replace(rule[0], "role:zamloan/", "role:zamloan-test/", 1)
	}
	for i, rule := range p.GroupingPolicies {
		for j := 0; j < 2; j++ {
			p.GroupingPolicies[i][j] = strings.Replace(rule[j], "role:zamloan/", "role:zamloan-test/", 1)
		}
	}
	// hr/bob 单独被拒绝，验证同名用户按顺序只取第一个组织（zamloan/bob），不合并
	p.Policies = append(p.Policies, []string{"hr/bob", "credit", "/api/credit/order", "GET", "deny", "zamloan-test/perm-deny"})
	e, _ := New(&fakeSource{policies: p}, Config{Domain: "credit"})
	if err := e.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := e.LoginOrganizations(); strings.Join(got, ",") != "zamloan,hr" {
		t.Fatalf("LoginOrganizations() = %v", got)
	}

	sub := func(name string) Subject { return Subject{Organization: "zamloan", Env: "test", Name: name} }
	for _, c := range []struct {
		name string
		want bool
	}{{"bob", true}, {"carol", true}, {"dave", false}} {
		if ok, err := e.EnforceSubject(sub(c.name), "/api/credit/order", "GET"); err != nil || ok != c.want {
			t.Errorf("%s = %v, %v; want %v", c.name, ok, err, c.want)
		}
	}
	if ok, err := e.EnforceSubject(Subject{Organization: "zamloan", Env: "test", Name: "credit_auditor", Kind: KindRole}, "/api/credit/order", "GET"); err != nil || !ok {
		t.Fatalf("role = %v, %v; want true", ok, err)
	}
	if d, err := e.DecideSubject(sub("carol"), "/api/credit/order", "GET"); err != nil || d != DecisionAllow {
		t.Fatalf("DecideSubject carol = %v, %v; want allow", d, err)
	}
	// 原始 ID 判定不受影响：hr/bob 被拒绝
	mustEnforce(t, e, "hr/bob", "/api/credit/order", "GET", false)
	for _, s := range []Subject{
		{Organization: "zamloan", Env: "pro", Name: "bob"},
		{Organization: "zamloan", Name: "bob"},
	} {
		if ok, err := e.EnforceSubject(s, "/api/credit/order", "GET"); ok || !errors.Is(err, ErrOrganizationMismatch) {
			t.Errorf("%+v: got %v, %v; want ErrOrganizationMismatch", s, ok, err)
		}
	}
}

func TestOwnAccountsIgnoreOtherOrganizations(t *testing.T) {
	// 没有登录组织：只用本组织的用户，即使规则里有同名的其他组织用户也不查找
	p := creditPolicies("v1", "zamloan/bob")
	e, _ := New(&fakeSource{policies: p}, Config{Domain: "credit"})
	if err := e.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	if ok, err := e.EnforceSubject(Subject{Organization: "zamloan", Name: "bob"}, "/api/credit/order", "GET"); err != nil || !ok {
		t.Fatalf("own bob = %v, %v; want true", ok, err)
	}
	p2 := creditPolicies("v1", "hr/bob")
	e2, _ := New(&fakeSource{policies: p2}, Config{Domain: "credit"})
	if err := e2.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	if ok, err := e2.EnforceSubject(Subject{Organization: "zamloan", Name: "bob"}, "/api/credit/order", "GET"); err != nil || ok {
		t.Fatalf("hr/bob without login organizations = %v, %v; want false", ok, err)
	}
}

func TestMixedUserOrganizations(t *testing.T) {
	// 混用模式：本组织 zamloan-test 和登录组织 zamloan 的用户都可授权，按 userOrganizations 顺序查找（本组织在前）
	p := creditPolicies("v1", "zamloan-test/alice", "zamloan/bob", "zamloan-test/carol", "zamloan/carol")
	p.Owner = "zamloan-test"
	p.LoginOrganizations = []string{"zamloan"}
	p.LoginMode = "Mixed"
	p.UserOrganizations = []string{"zamloan-test", "zamloan"}
	for i, rule := range p.Policies {
		p.Policies[i][0] = strings.Replace(rule[0], "role:zamloan/", "role:zamloan-test/", 1)
	}
	for i, rule := range p.GroupingPolicies {
		for j := 0; j < 2; j++ {
			p.GroupingPolicies[i][j] = strings.Replace(rule[j], "role:zamloan/", "role:zamloan-test/", 1)
		}
	}
	// 同名 carol：本组织的被单独拒绝，验证本组织在前、不合并
	p.Policies = append(p.Policies, []string{"zamloan-test/carol", "credit", "/api/credit/order", "GET", "deny", "zamloan-test/perm-deny"})
	e, _ := New(&fakeSource{policies: p}, Config{Domain: "credit"})
	if err := e.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := e.UserOrganizations(); strings.Join(got, ",") != "zamloan-test,zamloan" {
		t.Fatalf("UserOrganizations() = %v", got)
	}
	sub := func(name string) Subject { return Subject{Organization: "zamloan", Env: "test", Name: name} }
	for _, c := range []struct {
		name string
		want bool
	}{{"alice", true}, {"bob", true}, {"carol", false}, {"dave", false}} {
		if ok, err := e.EnforceSubject(sub(c.name), "/api/credit/order", "GET"); err != nil || ok != c.want {
			t.Errorf("%s = %v, %v; want %v", c.name, ok, err, c.want)
		}
	}
	// 完整 ID 判定可精确区分来源：zamloan/carol 允许
	mustEnforce(t, e, "zamloan/carol", "/api/credit/order", "GET", true)
}
