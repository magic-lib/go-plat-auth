package enforcer

import (
	"context"
	"errors"
	"testing"
)

func TestDecide(t *testing.T) {
	p := creditPolicies("v1", "zamloan/alice")
	p.Policies = append(p.Policies, []string{"role:zamloan/credit_auditor", "credit", "/api/credit/secret", "GET", "deny", "zamloan/perm-deny"})
	e, _ := New(&fakeSource{policies: p}, Config{Domain: "credit"})
	if err := e.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	user := func(name string) Subject { return Subject{Organization: "zamloan", Name: name} }

	cases := []struct {
		name string
		s    Subject
		obj  string
		want Decision
	}{
		{"允许", user("alice"), "/api/credit/list", DecisionAllow},
		{"拒绝优先", user("alice"), "/api/credit/secret", DecisionDeny},
		{"没有配置", user("alice"), "/api/order/list", DecisionNone},
		{"无关用户", user("bob"), "/api/credit/list", DecisionNone},
		{"子角色继承拒绝", Subject{Organization: "zamloan", Name: "credit_leader", Kind: KindRole}, "/api/credit/secret", DecisionDeny},
	}
	for _, c := range cases {
		got, err := e.DecideSubject(c.s, c.obj, "GET")
		if err != nil || got != c.want {
			t.Errorf("%s: got %v, %v; want %v", c.name, got, err, c.want)
		}
	}

	if _, err := e.DecideSubject(Subject{Organization: "zamloan"}, "/x", "GET"); !errors.Is(err, ErrInvalidSubject) {
		t.Errorf("非法主体应返回 ErrInvalidSubject，实际 %v", err)
	}
	if DecisionAllow.String() != "allow" || DecisionDeny.String() != "deny" || DecisionNone.String() != "none" {
		t.Error("Decision.String 不符合预期")
	}
}

func TestDecideBeforeLoad(t *testing.T) {
	e, _ := New(&fakeSource{}, Config{Domain: "credit"})
	if d, err := e.Decide("zamloan/alice", "/x", "GET"); d != DecisionNone || !errors.Is(err, ErrNotLoaded) {
		t.Errorf("got %v, %v", d, err)
	}
}
