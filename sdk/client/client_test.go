package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNewValidates(t *testing.T) {
	if _, err := New(Config{Endpoint: "http://x", ClientID: "id", ClientSecret: "s"}); err == nil {
		t.Fatal("missing organization should fail")
	}
	if _, err := New(Config{Endpoint: "::bad", ClientID: "id", ClientSecret: "s", Organization: "o"}); err == nil {
		t.Fatal("bad endpoint should fail")
	}
}

func TestGetPermissionPolicies(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, secret, ok := r.BasicAuth()
		if !ok || id != "cid" || secret != "csecret" {
			_, _ = w.Write([]byte(`{"status":"error","msg":"Unauthorized operation"}`))
			return
		}
		if r.URL.Path != "/api/get-permission-policies" {
			http.NotFound(w, r)
			return
		}
		q := r.URL.Query()
		if q.Get("owner") != "zamloan" || q.Get("domain") != "credit" {
			t.Errorf("unexpected query %s", r.URL.RawQuery)
		}
		if q.Get("version") == "v1" {
			_, _ = w.Write([]byte(`{"status":"ok","data":{"version":"v1","notModified":true}}`))
			return
		}
		_, _ = w.Write([]byte(`{"status":"ok","data":{"owner":"zamloan","domain":"credit","modelText":"m",
			"policies":[["zamloan/r","credit","/api/*","GET","allow","zamloan/p"]],
			"groupingPolicies":[["zamloan/alice","zamloan/r","credit"]],"version":"v1"}}`))
	}))
	defer srv.Close()

	c, err := New(Config{Endpoint: srv.URL + "/", ClientID: "cid", ClientSecret: "csecret", Organization: "zamloan"})
	if err != nil {
		t.Fatal(err)
	}
	p, err := c.GetPermissionPolicies(context.Background(), "credit", "")
	if err != nil {
		t.Fatal(err)
	}
	if p.Version != "v1" || len(p.Policies) != 1 || len(p.GroupingPolicies) != 1 || p.NotModified {
		t.Fatalf("unexpected policies %+v", p)
	}

	p, err = c.GetPermissionPolicies(context.Background(), "credit", "v1")
	if err != nil || !p.NotModified {
		t.Fatalf("want notModified, got %+v, %v", p, err)
	}

	bad, _ := New(Config{Endpoint: srv.URL, ClientID: "cid", ClientSecret: "wrong", Organization: "zamloan"})
	if _, err := bad.GetPermissionPolicies(context.Background(), "credit", ""); err == nil || !strings.Contains(err.Error(), "Unauthorized") {
		t.Fatalf("want Unauthorized error, got %v", err)
	}
}

func TestHTTPStatusError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()
	c, _ := New(Config{Endpoint: srv.URL, ClientID: "cid", ClientSecret: "s", Organization: "zamloan"})
	if _, err := c.GetPermissionPolicies(context.Background(), "credit", ""); err == nil || !strings.Contains(err.Error(), "502") {
		t.Fatalf("want status error, got %v", err)
	}
}

func TestRegisterMenuItems(t *testing.T) {
	var got struct {
		Owner  string     `json:"owner"`
		Domain string     `json:"domain"`
		Items  []MenuItem `json:"items"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if r.Method != http.MethodPost || r.URL.Path != "/api/register-menu-items" || r.URL.RawQuery != "" ||
			!ok || user != "id" || pass != "secret" || r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("unexpected request: %s %s %q", r.Method, r.URL.String(), r.Header.Get("Content-Type"))
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("decode body: %v", err)
		}
		_, _ = w.Write([]byte(`{"status":"ok","data":2}`))
	}))
	defer srv.Close()

	c, _ := New(Config{Endpoint: srv.URL, ClientID: "id", ClientSecret: "secret", Organization: "zamloan"})
	n, err := c.RegisterMenuItems(context.Background(), "credit-menu", []MenuItem{
		{Code: "menu:credit", Name: "信审"},
		{Code: "menu:credit:list", Name: "列表", ParentCode: "menu:credit"},
	})
	if err != nil || n != 2 {
		t.Fatalf("got %d, %v", n, err)
	}
	if got.Owner != "zamloan" || got.Domain != "credit-menu" || len(got.Items) != 2 || got.Items[1].ParentCode != "menu:credit" {
		t.Errorf("unexpected body: %+v", got)
	}

	if _, err := c.RegisterMenuItems(context.Background(), "", nil); err == nil {
		t.Error("empty domain should fail")
	}
}

func TestRegisterMenuItemsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"status":"error","msg":"the menu code: a is duplicated"}`))
	}))
	defer srv.Close()
	c, _ := New(Config{Endpoint: srv.URL, ClientID: "id", ClientSecret: "secret", Organization: "zamloan"})
	if _, err := c.RegisterMenuItems(context.Background(), "credit-menu", nil); err == nil || !strings.Contains(err.Error(), "duplicated") {
		t.Errorf("got %v", err)
	}
}

func TestEnvOrganization(t *testing.T) {
	cases := []struct{ org, env, want string }{
		{"zamloan", "", "zamloan"},
		{"zamloan", "test", "zamloan-test"},
		{"zamloan", "pro", "zamloan-pro"},
		{"zamloan", "release", "zamloan-release"},
	}
	for _, c := range cases {
		if got := OrganizationName(c.org, c.env); got != c.want {
			t.Errorf("OrganizationName(%q, %q) = %q, want %q", c.org, c.env, got, c.want)
		}
	}

	var owners []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			owners = append(owners, r.URL.Query().Get("owner"))
			_, _ = w.Write([]byte(`{"status":"ok","data":{"owner":"zamloan-test"}}`))
			return
		}
		var body struct {
			Owner string `json:"owner"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		owners = append(owners, body.Owner)
		_, _ = w.Write([]byte(`{"status":"ok","data":0}`))
	}))
	defer srv.Close()

	c, _ := New(Config{Endpoint: srv.URL, ClientID: "id", ClientSecret: "secret", Organization: "zamloan", Env: "test"})
	if c.Owner() != "zamloan-test" {
		t.Fatalf("Owner() = %q", c.Owner())
	}
	if _, err := c.GetPermissionPolicies(context.Background(), "credit", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := c.RegisterMenuItems(context.Background(), "credit-menu", nil); err != nil {
		t.Fatal(err)
	}
	if len(owners) != 2 || owners[0] != "zamloan-test" || owners[1] != "zamloan-test" {
		t.Errorf("owners = %v", owners)
	}
}
