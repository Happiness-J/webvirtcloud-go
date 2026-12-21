package web

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"webvirtcloud-go/internal/cluster"
	"webvirtcloud-go/internal/secret"
	"webvirtcloud-go/internal/store"
)

func TestPlacementSuggestionPicksLowerLoad(t *testing.T) {
	hosts, server := placementTestServer(t, []placementHost{
		{id: "a", name: "busy", uri: "qemu+ssh://busy.example/system"},
		{id: "b", name: "idle", uri: "qemu+ssh://idle.example/system"},
	})
	health := map[string]store.HostHealth{
		"a": {HostID: "a", Reachable: true, CPUPercent: 80, MemPercent: 70, RunningVMs: 4, CheckedAt: time.Now()},
		"b": {HostID: "b", Reachable: true, CPUPercent: 10, MemPercent: 20, RunningVMs: 1, CheckedAt: time.Now()},
	}
	got := server.placementSuggestion(placementTestRequest(), hosts, health, cluster.PolicyBalanced)
	if got.HostID != "b" || got.URI != "" || !strings.Contains(got.Reason, "idle") {
		t.Fatalf("suggestion = %#v", got)
	}
}

func TestPlacementSuggestionSkipsOfflineAndLocalHosts(t *testing.T) {
	hosts, server := placementTestServer(t, []placementHost{
		{id: "busy", name: "busy", uri: "qemu+ssh://busy.example/system"},
		{id: "idle", name: "idle", uri: "qemu+tls://idle.example/system"},
		{id: "local", name: "local", uri: "qemu:///session"},
		{id: "offline", name: "offline", uri: "qemu+ssh://offline.example/system"},
	})
	health := map[string]store.HostHealth{
		"busy":    {HostID: "busy", Reachable: true, CPUPercent: 70, MemPercent: 60, RunningVMs: 3, CheckedAt: time.Now()},
		"idle":    {HostID: "idle", Reachable: true, CPUPercent: 5, MemPercent: 10, RunningVMs: 0, CheckedAt: time.Now()},
		"local":   {HostID: "local", Reachable: true, CPUPercent: 1, MemPercent: 1, RunningVMs: 0, CheckedAt: time.Now()},
		"offline": {HostID: "offline", Reachable: false, CPUPercent: 1, MemPercent: 1, RunningVMs: 0, CheckedAt: time.Now()},
	}
	got := server.placementSuggestion(placementTestRequest(), hosts, health, cluster.PolicyBalanced)
	if got.HostID != "idle" || got.HostName != "idle" {
		t.Fatalf("suggestion = %#v, want the reachable migratable host", got)
	}
}

func TestPlacementSuggestionExplainsNoDestination(t *testing.T) {
	hosts, server := placementTestServer(t, []placementHost{
		{id: "local", name: "local", uri: "qemu:///system"},
		{id: "offline", name: "offline", uri: "qemu+ssh://offline.example/system"},
	})
	health := map[string]store.HostHealth{
		"local":   {HostID: "local", Reachable: true, CPUPercent: 1, MemPercent: 1, RunningVMs: 0, CheckedAt: time.Now()},
		"offline": {HostID: "offline", Reachable: false, CheckedAt: time.Now()},
	}
	got := server.placementSuggestion(placementTestRequest(), hosts, health, cluster.PolicyBalanced)
	if got.HostID != "" || got.HostName != "" || got.Reason != "可达主机不能接收迁移" {
		t.Fatalf("suggestion = %#v, want the reachable local host explained", got)
	}
}

type placementHost struct {
	id, name, uri string
}

func placementTestServer(t *testing.T, specs []placementHost) ([]store.Host, *Server) {
	t.Helper()
	cipher, err := secret.New(bytes32("placement-suggestion-test-key"))
	if err != nil {
		t.Fatal(err)
	}
	hosts := make([]store.Host, 0, len(specs))
	for _, spec := range specs {
		sealed, err := cipher.SealFor("host:"+spec.id, spec.uri)
		if err != nil {
			t.Fatal(err)
		}
		hosts = append(hosts, store.Host{ID: spec.id, Name: spec.name, URICiphertext: sealed, Enabled: true})
	}
	return hosts, &Server{cipher: cipher, log: slog.New(slog.NewTextHandler(io.Discard, nil))}
}

func placementTestRequest() *http.Request {
	return (&http.Request{}).WithContext(context.Background())
}

func bytes32(value string) []byte {
	key := make([]byte, 32)
	copy(key, value)
	return key
}

func TestPlacementSuggestionExplainsReachableLocalHost(t *testing.T) {
	hosts, server := placementTestServer(t, []placementHost{
		{id: "local", name: "local", uri: "qemu:///session"},
		{id: "down", name: "down", uri: "qemu+ssh://down.example/system"},
	})
	health := map[string]store.HostHealth{
		"local": {HostID: "local", Reachable: true, CPUPercent: 20, MemPercent: 30, RunningVMs: 1, CheckedAt: time.Now()},
		"down":  {HostID: "down", Reachable: false, Failures: 1, CheckedAt: time.Now()},
	}
	got := server.placementSuggestion(placementTestRequest(), hosts, health, cluster.PolicySpread)
	if got.HostID != "" || got.HostName != "" || got.Reason != "可达主机不能接收迁移" {
		t.Fatalf("suggestion = %#v", got)
	}
}

func TestClusterPageExplainsUnmigratableReachableHost(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "cluster", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Suggestion": cluster.Decision{Reason: "可达主机不能接收迁移"},
	}}
	var rendered strings.Builder
	if err := templates["cluster"].ExecuteTemplate(&rendered, "content", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	if strings.Contains(body, "还没有可用于建议的可达主机") || !strings.Contains(body, "可达主机不能接收迁移") {
		t.Fatal("reachable local host was described as unreachable: " + body)
	}
}

func TestClusterPagePunctuatesPlacementReason(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "cluster", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Suggestion": cluster.Decision{HostID: "b", HostName: "idle", Reason: "均衡放置：idle 的 CPU 与内存余量最大"},
	}}
	var rendered strings.Builder
	if err := templates["cluster"].ExecuteTemplate(&rendered, "content", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	if !strings.Contains(body, "余量最大。确认目标后") {
		t.Fatal("placement reason was not separated from the confirmation sentence: " + body)
	}
}
