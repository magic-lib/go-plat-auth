package notify

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeBus struct {
	mu        sync.Mutex
	published [][]byte
	err       error
	ch        chan []byte
	subErr    error
}

func (f *fakeBus) Publish(_ context.Context, channel string, payload []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	if channel != DefaultChannel {
		return errors.New("unexpected channel " + channel)
	}
	f.published = append(f.published, payload)
	return nil
}

func (f *fakeBus) Subscribe(context.Context, string) (<-chan []byte, error) {
	return f.ch, f.subErr
}

func (f *fakeBus) messages(t *testing.T) []Message {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	res := []Message{}
	for _, p := range f.published {
		var m Message
		if err := json.Unmarshal(p, &m); err != nil {
			t.Fatal(err)
		}
		res = append(res, m)
	}
	return res
}

func record(action, response, object string) string {
	b, _ := json.Marshal(map[string]any{
		"organization": "built-in", "action": action, "response": response, "object": object, "statusCode": 200,
	})
	return string(b)
}

func post(h http.Handler, token, body string) int {
	req := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(body))
	if token != "" {
		req.Header.Set(TokenHeader, token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code
}

func TestWebhookHandler(t *testing.T) {
	bus := &fakeBus{}
	h, err := NewWebhookHandler(WebhookOptions{Publisher: bus, Token: "s3"})
	if err != nil {
		t.Fatal(err)
	}

	ok := `{status:"ok", msg:""}`
	cases := []struct {
		name, token, body string
		status            int
	}{
		{"转发 update-role", "s3", record("update-role", ok, `{"owner":"zamloan","name":"credit_auditor"}`), 204},
		{"批量上传取不到对象", "s3", record("upload-users", ok, ""), 204},
		{"无关事件", "s3", record("update-application", ok, `{"owner":"admin"}`), 204},
		{"执行失败", "s3", record("update-role", `{status:"error", msg:"Unauthorized operation"}`, `{"owner":"zamloan"}`), 204},
		{"密钥错误", "bad", record("update-role", ok, ""), 401},
		{"没有密钥", "", record("update-role", ok, ""), 401},
		{"不是 JSON", "s3", "abc", 400},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := post(h, c.token, c.body); got != c.status {
				t.Fatalf("status = %d, want %d", got, c.status)
			}
		})
	}

	msgs := bus.messages(t)
	if len(msgs) != 2 {
		t.Fatalf("published %d messages, want 2: %+v", len(msgs), msgs)
	}
	if msgs[0].Organization != "zamloan" || msgs[0].Action != "update-role" || msgs[0].Name != "credit_auditor" || msgs[0].Time == "" {
		t.Fatalf("unexpected message %+v", msgs[0])
	}
	if msgs[1].Organization != "" || msgs[1].Action != "upload-users" {
		t.Fatalf("unexpected message %+v", msgs[1])
	}

	req := httptest.NewRequest(http.MethodGet, "/webhook", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET status = %d", rec.Code)
	}
}

func TestWebhookPublishError(t *testing.T) {
	var gotErr error
	bus := &fakeBus{err: errors.New("redis down")}
	h, _ := NewWebhookHandler(WebhookOptions{Publisher: bus, Token: "s3", OnError: func(err error) { gotErr = err }})
	if got := post(h, "s3", record("add-role", `{status:"ok"}`, `{"owner":"zamloan"}`)); got != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502", got)
	}
	if gotErr == nil || !strings.Contains(gotErr.Error(), "redis down") {
		t.Fatalf("OnError got %v", gotErr)
	}
}

func TestWebhookCustomActionsAndValidation(t *testing.T) {
	if _, err := NewWebhookHandler(WebhookOptions{Token: "s3"}); err == nil {
		t.Fatal("missing publisher should fail")
	}
	if _, err := NewWebhookHandler(WebhookOptions{Publisher: &fakeBus{}}); err == nil {
		t.Fatal("missing token should fail")
	}
	bus := &fakeBus{}
	h, _ := NewWebhookHandler(WebhookOptions{Publisher: bus, Token: "s3", Actions: []string{"update-application"}})
	post(h, "s3", record("update-role", `{status:"ok"}`, ""))
	post(h, "s3", record("update-application", `{status:"ok"}`, ""))
	if msgs := bus.messages(t); len(msgs) != 1 || msgs[0].Action != "update-application" {
		t.Fatalf("unexpected %+v", msgs)
	}
}

func TestStartFiltersByOrganization(t *testing.T) {
	ch := make(chan []byte, 8)
	var mu sync.Mutex
	got := []string{}
	var errs []error
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	err := Start(ctx, &fakeBus{ch: ch}, SubscribeOptions{Organization: "zamloan", OnError: func(err error) {
		mu.Lock()
		errs = append(errs, err)
		mu.Unlock()
	}}, func(m Message) {
		mu.Lock()
		got = append(got, m.Action+"@"+m.Organization)
		mu.Unlock()
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, m := range []Message{{Organization: "zamloan", Action: "update-role"}, {Organization: "other", Action: "add-role"}, {Action: "upload-users"}} {
		b, _ := json.Marshal(m)
		ch <- b
	}
	ch <- []byte("not json")

	deadline := time.Now().Add(2 * time.Second)
	for {
		mu.Lock()
		n, e := len(got), len(errs)
		mu.Unlock()
		if n == 2 && e == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("got %v, errs %v", got, errs)
		}
		time.Sleep(5 * time.Millisecond)
	}
	mu.Lock()
	defer mu.Unlock()
	if got[0] != "update-role@zamloan" || got[1] != "upload-users@" {
		t.Fatalf("got %v", got)
	}
}

func TestStartReportsClosedSubscription(t *testing.T) {
	ch := make(chan []byte)
	done := make(chan error, 1)
	if err := Start(context.Background(), &fakeBus{ch: ch}, SubscribeOptions{OnError: func(err error) { done <- err }}, func(Message) {}); err != nil {
		t.Fatal(err)
	}
	close(ch)
	select {
	case err := <-done:
		if !strings.Contains(err.Error(), "closed") {
			t.Fatalf("unexpected %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("closed subscription not reported")
	}
}

func TestStartValidation(t *testing.T) {
	if err := Start(context.Background(), nil, SubscribeOptions{}, func(Message) {}); err == nil {
		t.Fatal("nil subscriber should fail")
	}
	if err := Start(context.Background(), &fakeBus{subErr: errors.New("dial")}, SubscribeOptions{}, func(Message) {}); err == nil || !strings.Contains(err.Error(), "dial") {
		t.Fatalf("subscribe error not returned: %v", err)
	}
}
