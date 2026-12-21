package webhook

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestSendPostsJSONWithBearerAndSurvivesRejection(t *testing.T) {
	const token = "webhook-test-token"
	var mu sync.Mutex
	var got []recordedDelivery
	statuses := []int{http.StatusNoContent, http.StatusInternalServerError}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read body: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		mu.Lock()
		got = append(got, recordedDelivery{
			method: r.Method,
			path:   r.URL.Path,
			ctype:  r.Header.Get("Content-Type"),
			agent:  r.Header.Get("User-Agent"),
			auth:   r.Header.Get("Authorization"),
			body:   append([]byte(nil), body...),
		})
		status := http.StatusNoContent
		if n := len(got); n <= len(statuses) {
			status = statuses[n-1]
		}
		mu.Unlock()
		w.WriteHeader(status)
	}))
	defer server.Close()

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	client := New(server.URL+"/hooks/ops", token, time.Second, log)
	if client == nil || !client.Enabled() {
		t.Fatal("configured client is disabled")
	}
	occurred := time.Date(2026, 12, 21, 1, 2, 3, 0, time.UTC)
	client.Send(Event{
		Action:   "job.accepted",
		Actor:    "operator",
		HostID:   "host_test",
		VM:       "web-prod",
		JobID:    "job_test",
		Detail:   map[string]any{"kind": "vm-action", "tool": "virsh", "label": "API web-prod: shutdown"},
		Occurred: occurred,
	})
	client.Send(Event{Action: "auth.login", Actor: "operator", Occurred: occurred})

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		n := len(got)
		mu.Unlock()
		if n >= 2 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(got) != 2 {
		t.Fatalf("deliveries = %d, want 2", len(got))
	}
	events := map[string]Event{}
	for i, delivery := range got {
		if delivery.method != http.MethodPost || delivery.path != "/hooks/ops" {
			t.Fatalf("delivery %d request = %s %s", i, delivery.method, delivery.path)
		}
		if delivery.ctype != "application/json" || delivery.agent != "webvirtcloud-go" {
			t.Fatalf("delivery %d headers content-type=%q user-agent=%q", i, delivery.ctype, delivery.agent)
		}
		if delivery.auth != "Bearer "+token {
			t.Fatal("delivery authorization does not match the configured bearer token")
		}
		if delivery.signature != "" || delivery.timestamp != "" {
			t.Fatal("request without a secret included signature headers")
		}
		var event Event
		if err := json.Unmarshal(delivery.body, &event); err != nil {
			t.Fatalf("delivery %d json: %v", i, err)
		}
		if !event.Occurred.Equal(occurred) || event.Actor != "operator" {
			t.Fatalf("delivery %d identity = %+v", i, event)
		}
		events[event.Action] = event
	}
	accepted, ok := events["job.accepted"]
	if !ok || accepted.HostID != "host_test" || accepted.VM != "web-prod" || accepted.JobID != "job_test" {
		t.Fatalf("accepted payload = %+v", accepted)
	}
	if accepted.Detail["kind"] != "vm-action" || accepted.Detail["tool"] != "virsh" {
		t.Fatalf("accepted detail = %#v", accepted.Detail)
	}
	login, ok := events["auth.login"]
	if !ok || login.HostID != "" || login.JobID != "" || login.VM != "" {
		t.Fatalf("login payload = %+v", login)
	}
}

func TestSendEmptyURLAndNilClientAreNoops(t *testing.T) {
	if New("  ", "token", time.Second, nil) != nil {
		t.Fatal("blank URL created a client")
	}
	var client *Client
	client.Send(Event{Action: "auth.login"})
	if client.Enabled() {
		t.Fatal("nil client reported enabled")
	}
}

func TestSendSignsBodyWhenSecretConfigured(t *testing.T) {
	const token = "webhook-test-token"
	const secret = "webhook-test-secret-value-32-bytes"
	var mu sync.Mutex
	var got recordedDelivery
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read body: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		mu.Lock()
		got = recordedDelivery{
			method: r.Method, path: r.URL.Path, ctype: r.Header.Get("Content-Type"),
			agent: r.Header.Get("User-Agent"), auth: r.Header.Get("Authorization"),
			timestamp: r.Header.Get("X-WVC-Timestamp"), signature: r.Header.Get("X-WVC-Signature"),
			body: append([]byte(nil), body...),
		}
		mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client := NewWithSecret(server.URL+"/hooks/ops", token, secret, time.Second, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if !client.Signed() {
		t.Fatal("configured secret did not enable signing")
	}
	occurred := time.Date(2026, 12, 21, 1, 2, 3, 0, time.UTC)
	client.Send(Event{Action: "auth.login", Actor: "operator", Occurred: occurred, Detail: map[string]any{"role": "admin"}})
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		ready := len(got.body) > 0
		mu.Unlock()
		if ready {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	mu.Lock()
	defer mu.Unlock()
	if got.auth != "Bearer "+token || got.timestamp != strconv.FormatInt(occurred.Unix(), 10) {
		t.Fatalf("auth/timestamp = %q %q", got.auth, got.timestamp)
	}
	if got.signature != "sha256="+signWebhook(secret, got.timestamp, got.body) {
		t.Fatal("signature does not match HMAC-SHA256 of timestamp and raw body")
	}
	if !strings.Contains(string(got.body), `"action":"auth.login"`) {
		t.Fatalf("body = %s", got.body)
	}
}

func TestSendOmitsSignatureWithoutSecret(t *testing.T) {
	var mu sync.Mutex
	var hits int
	var signature, timestamp string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits++
		signature = r.Header.Get("X-WVC-Signature")
		timestamp = r.Header.Get("X-WVC-Timestamp")
		mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	client := New(server.URL, "", time.Second, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if client.Signed() {
		t.Fatal("empty secret reported signing")
	}
	client.Send(Event{Action: "auth.login", Occurred: time.Unix(1, 0).UTC()})
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		ready := hits > 0
		mu.Unlock()
		if ready {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	mu.Lock()
	defer mu.Unlock()
	if hits != 1 {
		t.Fatalf("deliveries = %d, want 1", hits)
	}
	if signature != "" || timestamp != "" {
		t.Fatalf("unsigned request carried signature headers timestamp=%q signature=%q", timestamp, signature)
	}
}

func TestSendLogsRejectionWithoutSecret(t *testing.T) {
	const secret = "webhook-test-secret-value-32-bytes"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()
	logs := &lockedBuffer{}
	client := NewWithSecret(server.URL, "", secret, time.Second, slog.New(slog.NewTextHandler(logs, nil)))
	client.Send(Event{Action: "host.unreachable", Occurred: time.Unix(2, 0).UTC()})
	deadline := time.Now().Add(2 * time.Second)
	var logged string
	for time.Now().Before(deadline) {
		logged = logs.String()
		if strings.Contains(logged, "webhook rejected") {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !strings.Contains(logged, "webhook rejected") || !strings.Contains(logged, "status=500") {
		t.Fatalf("log = %q", logged)
	}
	if strings.Contains(logged, secret) {
		t.Fatal("webhook secret appeared in the rejection log")
	}
}

type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func signWebhook(secret, timestamp string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(timestamp))
	_, _ = mac.Write([]byte("."))
	_, _ = mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

type recordedDelivery struct {
	method    string
	path      string
	ctype     string
	agent     string
	auth      string
	timestamp string
	signature string
	body      []byte
}
