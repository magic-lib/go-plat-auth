package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/magic-lib/go-plat-auth/sdk/casdoorauth"
)

type fakeVerifier struct{}

func (fakeVerifier) Verify(token string) (*casdoorauth.Claims, error) {
	if !strings.HasPrefix(token, "ok-") {
		return nil, errors.New("bad token")
	}
	return &casdoorauth.Claims{Owner: "zamloan", Name: strings.TrimPrefix(token, "ok-")}, nil
}

type fakeAuthorizer struct{ err error }

func (f fakeAuthorizer) Enforce(sub, obj, act string) (bool, error) {
	if f.err != nil {
		return false, f.err
	}
	return sub == "zamloan/alice" && strings.HasPrefix(obj, "/api/credit/") && act == http.MethodGet, nil
}

func newHandler(t *testing.T, opts Options) http.Handler {
	t.Helper()
	mw, err := New(opts)
	if err != nil {
		t.Fatal(err)
	}
	return mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, ok := ClaimsFromContext(r.Context())
		if !ok {
			t.Error("claims missing from context")
			return
		}
		_, _ = w.Write([]byte(c.UserID()))
	}))
}

func do(h http.Handler, method, path, auth string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestMiddleware(t *testing.T) {
	h := newHandler(t, Options{
		Verifier:   fakeVerifier{},
		Authorizer: fakeAuthorizer{},
		Skipper:    func(r *http.Request) bool { return r.URL.Path == "/health" },
	})

	cases := []struct {
		name, method, path, auth string
		status                   int
		body                     string
	}{
		{"允许", http.MethodGet, "/api/credit/order", "Bearer ok-alice", 200, "zamloan/alice"},
		{"bearer 小写", http.MethodGet, "/api/credit/order", "bearer ok-alice", 200, "zamloan/alice"},
		{"没有令牌", http.MethodGet, "/api/credit/order", "", 401, "missing bearer token"},
		{"不是 Bearer", http.MethodGet, "/api/credit/order", "Basic abc", 401, "missing bearer token"},
		{"令牌无效", http.MethodGet, "/api/credit/order", "Bearer bad", 401, "invalid token"},
		{"无权限的方法", http.MethodPost, "/api/credit/order", "Bearer ok-alice", 403, "permission denied"},
		{"无权限的用户", http.MethodGet, "/api/credit/order", "Bearer ok-bob", 403, "permission denied"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := do(h, c.method, c.path, c.auth)
			if rec.Code != c.status || !strings.Contains(rec.Body.String(), c.body) {
				t.Fatalf("got %d %s, want %d containing %q", rec.Code, rec.Body.String(), c.status, c.body)
			}
		})
	}

	// Skipper 跳过的请求直接进入下一层（这里下一层取不到 claims，只检查没有被拦截）
	mw, _ := New(Options{Verifier: fakeVerifier{}, Authorizer: fakeAuthorizer{}, Skipper: func(r *http.Request) bool { return r.URL.Path == "/health" }})
	called := false
	hh := mw(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
	if rec := do(hh, http.MethodGet, "/health", ""); rec.Code != 200 || !called {
		t.Fatalf("skipped request should pass, got %d", rec.Code)
	}
}

func TestMiddlewareEnforceError(t *testing.T) {
	h := newHandler(t, Options{Verifier: fakeVerifier{}, Authorizer: fakeAuthorizer{err: errors.New("not loaded")}})
	if rec := do(h, http.MethodGet, "/api/credit/order", "Bearer ok-alice"); rec.Code != 500 {
		t.Fatalf("got %d, want 500", rec.Code)
	}
}

func TestCustomDeniedAndGoZero(t *testing.T) {
	var gotStatus int
	mw, err := New(Options{
		Verifier:   fakeVerifier{},
		Authorizer: fakeAuthorizer{},
		OnDenied: func(w http.ResponseWriter, _ *http.Request, status int, _ error) {
			gotStatus = status
			w.WriteHeader(http.StatusTeapot)
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	h := GoZero(mw)(func(http.ResponseWriter, *http.Request) {})
	if rec := do(h, http.MethodGet, "/api/credit/order", ""); rec.Code != http.StatusTeapot || gotStatus != 401 {
		t.Fatalf("got %d / %d", rec.Code, gotStatus)
	}
}

func TestNewValidates(t *testing.T) {
	if _, err := New(Options{Verifier: fakeVerifier{}}); err == nil {
		t.Fatal("missing authorizer should fail")
	}
}
