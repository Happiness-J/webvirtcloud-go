package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"webvirtcloud-go/internal/store"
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

func TestSendFailureLogOmitsURLQuerySecret(t *testing.T) {
	const secret = "webhook-query-secret-value"
	logs := &lockedBuffer{}
	client := NewWithSecret("http://127.0.0.1:1/hooks?token="+secret, "", "", time.Second, slog.New(slog.NewTextHandler(logs, nil)))
	client.Send(Event{Action: "host.unreachable", Occurred: time.Unix(3, 0).UTC()})
	deadline := time.Now().Add(2 * time.Second)
	var logged string
	for time.Now().Before(deadline) {
		logged = logs.String()
		if strings.Contains(logged, "send webhook") {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !strings.Contains(logged, "send webhook") || !strings.Contains(logged, "error=network") {
		t.Fatalf("log = %q", logged)
	}
	if strings.Contains(logged, secret) || strings.Contains(logged, "token=") {
		t.Fatal("webhook URL query appeared in the failure log")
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

type memoryRecorder struct {
	mu    sync.Mutex
	items map[string]store.WebhookDelivery
}

func newMemoryRecorder() *memoryRecorder {
	return &memoryRecorder{items: map[string]store.WebhookDelivery{}}
}

func (m *memoryRecorder) InsertWebhookDelivery(_ context.Context, item store.WebhookDelivery) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	item.CreatedAt = time.Unix(1, 0).UTC()
	item.UpdatedAt = item.CreatedAt
	m.items[item.ID] = item
	return nil
}

func (m *memoryRecorder) UpdateWebhookDelivery(_ context.Context, item store.WebhookDelivery) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	current, ok := m.items[item.ID]
	if !ok {
		return errors.New("missing delivery")
	}
	current.Status = item.Status
	current.StatusCode = item.StatusCode
	current.ErrorClass = item.ErrorClass
	current.Attempts = item.Attempts
	current.NextAttemptAt = item.NextAttemptAt
	current.UpdatedAt = time.Unix(2, 0).UTC()
	m.items[item.ID] = current
	return nil
}

func (m *memoryRecorder) ClaimDueWebhookDeliveries(_ context.Context, now time.Time, limit int) ([]store.WebhookDelivery, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var items []store.WebhookDelivery
	for _, item := range m.items {
		if item.Status == "pending" && !item.NextAttemptAt.After(now) {
			items = append(items, item)
		}
	}
	if len(items) > limit {
		items = items[:limit]
	}
	return items, nil
}

func (m *memoryRecorder) list() []store.WebhookDelivery {
	m.mu.Lock()
	defer m.mu.Unlock()
	items := make([]store.WebhookDelivery, 0, len(m.items))
	for _, item := range m.items {
		items = append(items, item)
	}
	return items
}

func (m *memoryRecorder) only() store.WebhookDelivery {
	items := m.list()
	if len(items) != 1 {
		panic(len(items))
	}
	return items[0]
}

func TestSendRetriesServerErrorThenRecordsSuccess(t *testing.T) {
	var mu sync.Mutex
	var hits int
	var stamps []string
	var signatures []string
	var bodies [][]byte
	const secret = "webhook-test-secret-value-32-bytes"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		hits++
		stamps = append(stamps, r.Header.Get("X-WVC-Timestamp"))
		signatures = append(signatures, r.Header.Get("X-WVC-Signature"))
		bodies = append(bodies, append([]byte(nil), body...))
		status := http.StatusInternalServerError
		if hits >= 2 {
			status = http.StatusOK
		}
		mu.Unlock()
		w.WriteHeader(status)
	}))
	defer server.Close()

	records := newMemoryRecorder()
	client := NewWithStore(server.URL+"/hooks", "webhook-test-token", secret, time.Second, slog.New(slog.NewTextHandler(io.Discard, nil)), records)
	start := time.Unix(1_700_000_000, 0).UTC()
	var nowMu sync.Mutex
	current := start
	client.now = func() time.Time {
		nowMu.Lock()
		defer nowMu.Unlock()
		return current
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go client.Run(ctx)
	client.Send(Event{Action: "auth.login", Actor: "operator", Occurred: start})

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		item := records.list()
		if len(item) == 1 && item[0].Status == "delivered" {
			break
		}
		nowMu.Lock()
		current = current.Add(time.Second)
		nowMu.Unlock()
		time.Sleep(20 * time.Millisecond)
	}
	item := records.only()
	if item.Status != "delivered" || item.Attempts != 2 || item.StatusCode != http.StatusOK {
		t.Fatalf("delivery = %+v", item)
	}
	if item.Action != "auth.login" || item.ErrorClass != "" || item.TargetHost == "" {
		t.Fatalf("record fields = %+v", item)
	}
	if strings.Contains(item.PayloadSHA256, secret) || len(item.PayloadSHA256) != 64 {
		t.Fatalf("digest = %q", item.PayloadSHA256)
	}
	mu.Lock()
	defer mu.Unlock()
	if hits != 2 {
		t.Fatalf("hits = %d, want 2", hits)
	}
	if stamps[0] != strconv.FormatInt(start.Unix(), 10) {
		t.Fatalf("first signature timestamp = %q", stamps[0])
	}
	if stamps[1] == stamps[0] {
		t.Fatalf("retry reused the original signature timestamp: %v", stamps)
	}
	for i := range bodies {
		if signatures[i] != "sha256="+signWebhook(secret, stamps[i], bodies[i]) {
			t.Fatalf("attempt %d signature mismatch", i)
		}
		if bytes.Contains(bodies[i], []byte(secret)) {
			t.Fatal("secret leaked into the body")
		}
	}
}

func TestSendStopsAfterThreeServerErrors(t *testing.T) {
	var mu sync.Mutex
	hits := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits++
		mu.Unlock()
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer server.Close()
	records := newMemoryRecorder()
	client := NewWithStore(server.URL, "", "", time.Second, slog.New(slog.NewTextHandler(io.Discard, nil)), records)
	start := time.Unix(1_800_000_000, 0).UTC()
	var nowMu sync.Mutex
	current := start
	client.now = func() time.Time {
		nowMu.Lock()
		defer nowMu.Unlock()
		return current
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go client.Run(ctx)
	client.Send(Event{Action: "job.accepted", Occurred: start})
	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		items := records.list()
		if len(items) == 1 && items[0].Status == "failed" {
			break
		}
		nowMu.Lock()
		current = current.Add(5 * time.Second)
		nowMu.Unlock()
		time.Sleep(15 * time.Millisecond)
	}
	item := records.only()
	if item.Status != "failed" || item.Attempts != 3 || item.StatusCode != http.StatusBadGateway || item.ErrorClass != "http_5xx" {
		t.Fatalf("delivery = %+v", item)
	}
	mu.Lock()
	defer mu.Unlock()
	if hits != 3 {
		t.Fatalf("hits = %d, want 3", hits)
	}
}

func TestSendRetriesTooManyRequestsThenFails(t *testing.T) {
	var mu sync.Mutex
	hits := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits++
		mu.Unlock()
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer server.Close()
	records := newMemoryRecorder()
	client := NewWithStore(server.URL, "", "", time.Second, slog.New(slog.NewTextHandler(io.Discard, nil)), records)
	start := time.Unix(1_900_000_000, 0).UTC()
	var nowMu sync.Mutex
	current := start
	client.now = func() time.Time {
		nowMu.Lock()
		defer nowMu.Unlock()
		return current
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go client.Run(ctx)
	client.Send(Event{Action: "job.accepted", Occurred: start})
	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		items := records.list()
		if len(items) == 1 && items[0].Status == "failed" && items[0].Attempts == 3 {
			break
		}
		nowMu.Lock()
		current = current.Add(5 * time.Second)
		nowMu.Unlock()
		time.Sleep(15 * time.Millisecond)
	}
	item := records.only()
	mu.Lock()
	defer mu.Unlock()
	if hits != 3 {
		t.Fatalf("hits = %d, want 3", hits)
	}
	if item.Status != "failed" || item.StatusCode != http.StatusTooManyRequests || item.ErrorClass != "http_4xx" {
		t.Fatalf("delivery = %+v", item)
	}
}

func TestSendDoesNotRetryClientError(t *testing.T) {
	var mu sync.Mutex
	hits := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits++
		mu.Unlock()
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer server.Close()
	records := newMemoryRecorder()
	client := NewWithStore(server.URL, "", "", time.Second, slog.New(slog.NewTextHandler(io.Discard, nil)), records)
	client.Send(Event{Action: "auth.login", Occurred: time.Unix(10, 0).UTC()})
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		items := records.list()
		if len(items) == 1 && items[0].Status == "rejected" {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	time.Sleep(100 * time.Millisecond)
	item := records.only()
	if item.Status != "rejected" || item.Attempts != 1 || item.ErrorClass != "http_4xx" || item.StatusCode != http.StatusBadRequest {
		t.Fatalf("delivery = %+v", item)
	}
	mu.Lock()
	if hits != 1 {
		t.Fatalf("hits = %d, want 1", hits)
	}
	mu.Unlock()
}

func TestRecoverLeavesFirstAttemptAlone(t *testing.T) {
	var mu sync.Mutex
	started := make(chan struct{})
	release := make(chan struct{})
	hits := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits++
		mu.Unlock()
		select {
		case <-started:
		default:
			close(started)
		}
		<-release
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	records := newMemoryRecorder()
	client := NewWithStore(server.URL+"/hooks", "", "webhook-test-secret-value-32-bytes", 2*time.Second, slog.New(slog.NewTextHandler(io.Discard, nil)), records)
	occurred := time.Unix(1_700_000_100, 0).UTC()
	client.Send(Event{Action: "auth.login", Occurred: occurred})
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("first delivery did not start")
	}
	client.recover(context.Background())
	if items := records.list(); len(items) != 0 {
		t.Fatalf("first attempt was recorded before it finished: %+v", items)
	}
	close(release)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		items := records.list()
		if len(items) == 1 && items[0].Status == "delivered" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	item := records.only()
	if item.Status != "delivered" || item.Attempts != 1 {
		t.Fatalf("delivery = %+v", item)
	}
	client.recover(context.Background())
	item = records.only()
	if item.Status != "delivered" {
		t.Fatalf("recover changed a finished delivery: %+v", item)
	}
	mu.Lock()
	defer mu.Unlock()
	if hits != 1 {
		t.Fatalf("hits = %d, want 1", hits)
	}
}

func TestRecoverAbandonsDeliveryWithoutBody(t *testing.T) {
	records := newMemoryRecorder()
	if err := records.InsertWebhookDelivery(context.Background(), store.WebhookDelivery{
		ID: "whd_restart", Action: "auth.login", Status: "pending", Attempts: 1, OccurredAt: time.Unix(3, 0).UTC(),
	}); err != nil {
		t.Fatal(err)
	}
	client := NewWithStore("http://127.0.0.1:9/hook", "", "", time.Second, slog.New(slog.NewTextHandler(io.Discard, nil)), records)
	client.recover(context.Background())
	item := records.only()
	if item.Status != "abandoned" || item.ErrorClass != "abandoned" || item.Attempts != 1 {
		t.Fatalf("delivery = %+v", item)
	}
}
