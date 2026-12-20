package client

import (
	"context"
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
