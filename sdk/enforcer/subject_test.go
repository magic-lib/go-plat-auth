package enforcer

import (
	"context"
	"errors"
	"testing"
)

func TestSubjectID(t *testing.T) {
	id, err := Subject{Organization: "zamloan", Name: "alice"}.ID()
	if err != nil || id != "zamloan/alice" {
		t.Fatalf("ID() = %q, %v", id, err)
	}

	bad := []Subject{
		{Organization: "", Name: "alice"},
		{Organization: "zamloan", Name: ""},
		{Organization: "zamloan/", Name: "alice"},
		{Organization: "zamloan", Name: "zamloan/alice"},
		{Organization: "zamloan", Name: " alice"},
		{Organization: "zamloan ", Name: "alice"},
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

	cases := []struct {
		name string
		s    Subject
		act  string
		want bool
	}{
		{"用户允许", user("alice"), "GET", true},
		{"用户无权限的方法", user("alice"), "POST", false},
		{"其他用户", user("bob"), "GET", false},
		{"角色", user("credit_auditor"), "GET", true},
		{"子角色继承", user("credit_leader"), "GET", true},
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

	roles := []Subject{user("manager_admin"), user("credit_leader")}
	if ok, err := e.EnforceAny(roles, "/api/credit/order", "GET"); err != nil || !ok {
		t.Fatalf("EnforceAny = %v, %v; want true", ok, err)
	}
	if ok, err := e.EnforceAny([]Subject{user("manager_admin")}, "/api/credit/order", "GET"); err != nil || ok {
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
