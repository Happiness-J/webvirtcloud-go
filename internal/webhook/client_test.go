package webhook

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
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

type recordedDelivery struct {
	method string
	path   string
	ctype  string
	agent  string
	auth   string
	body   []byte
}
