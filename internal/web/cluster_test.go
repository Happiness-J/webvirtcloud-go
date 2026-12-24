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

func TestPlacementSuggestionPrefersRecoveredHost(t *testing.T) {
	hosts, server := placementTestServer(t, []placementHost{
		{id: "steady", name: "steady", uri: "qemu+ssh://steady.example/system"},
		{id: "back", name: "back", uri: "qemu+ssh://back.example/system"},
	})
	health := map[string]store.HostHealth{
		"steady": {HostID: "steady", Reachable: true, CPUPercent: 10, MemPercent: 10, RunningVMs: 1, CheckedAt: time.Now()},
		"back":   {HostID: "back", Reachable: true, Recovered: true, CPUPercent: 10, MemPercent: 10, RunningVMs: 1, CheckedAt: time.Now()},
	}
	got := server.placementSuggestion(placementTestRequest(), hosts, health, cluster.PolicyBalanced)
	if got.HostID != "back" || !strings.Contains(got.Reason, "刚恢复") {
		t.Fatalf("suggestion = %#v, want the recovered host first", got)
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

func TestClusterPageExplainsExcludedHosts(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	checked := time.Now()
	page := pageData{Title: "cluster", CSRF: "csrf", User: &store.User{Role: "admin"}, Data: map[string]any{
		"Suggestion": cluster.Decision{HostID: "live", HostName: "live", Reason: "均衡放置：live 的 CPU 与内存余量最大"},
		"Hosts": []store.Host{
			{ID: "live", Name: "live", Enabled: true},
			{ID: "off", Name: "off", Enabled: false},
			{ID: "down", Name: "down", Enabled: true},
			{ID: "hold", Name: "hold", Enabled: true, Maintenance: true},
		},
		"Trends": map[string]hostCapacityTrend{},
		"Health": map[string]store.HostHealth{
			"live": {HostID: "live", Reachable: true, CPUPercent: 12, MemPercent: 20, RunningVMs: 1, CheckedAt: checked},
			"off":  {HostID: "off", Reachable: true, CPUPercent: 90, MemPercent: 90, RunningVMs: 4, CheckedAt: checked},
			"down": {HostID: "down", Reachable: false, CPUPercent: 0, MemPercent: 0, Failures: 2, CheckedAt: checked},
			"hold": {HostID: "hold", Reachable: true, CPUPercent: 1, MemPercent: 1, CheckedAt: checked},
		},
	}}
	var rendered strings.Builder
	if err := templates["cluster"].ExecuteTemplate(&rendered, "content", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{">建议<", "已禁用", "不探活", "不可达", "维护中", ">12%<"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, ">90%<") || strings.Contains(body, ">0%<") {
		t.Fatal("disabled or unreachable load was shown as a percentage")
	}
}

func TestCreatePageRepeatsPlacementAdvice(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "create", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Host":       store.Host{ID: "local", Name: "local", Enabled: true},
		"Suggestion": cluster.Decision{HostID: "remote", HostName: "remote", Reason: "均衡放置：remote 的 CPU 与内存余量最大"},
		"OSProfiles": osProfiles(), "Sizes": vmSizes(),
	}}
	var rendered strings.Builder
	if err := templates["vm_create"].ExecuteTemplate(&rendered, "content", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"优先使用 remote", "当前页是 local，不是建议主机", "不会自动改到另一台主机"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s", want)
		}
	}
}

func TestVMListSkipsCreateOnDisabledHost(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vms", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Groups": []vmGroup{{Host: store.Host{ID: "off", Name: "off", Enabled: false}, Err: "主机已禁用"}},
	}}
	var rendered strings.Builder
	if err := templates["vms"].ExecuteTemplate(&rendered, "content", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	if strings.Contains(body, "/vms/new") {
		t.Fatal("disabled host still offered create: " + body)
	}
}

func TestVMListCreateFollowsPlacement(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vms", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Suggestion": cluster.Decision{HostID: "idle", HostName: "idle"},
		"Groups": []vmGroup{
			{Host: store.Host{ID: "down", Name: "down", Enabled: true}, Err: "无法读取虚拟机清单，请检查主机连接或查看服务日志"},
			{Host: store.Host{ID: "idle", Name: "idle", Enabled: true}},
		},
	}}
	var rendered strings.Builder
	if err := templates["vms"].ExecuteTemplate(&rendered, "content", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	if strings.Contains(body, "/hosts/down/vms/new") || strings.Count(body, "/hosts/idle/vms/new") != 2 {
		t.Fatalf("create links = down %v idle %d", strings.Contains(body, "/hosts/down/vms/new"), strings.Count(body, "/hosts/idle/vms/new"))
	}
}

func TestVMListCreateSkipsUnreachableWhenNoSuggestion(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vms", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Groups": []vmGroup{
			{Host: store.Host{ID: "down", Name: "down", Enabled: true}, Err: "无法读取虚拟机清单，请检查主机连接或查看服务日志"},
			{Host: store.Host{ID: "idle", Name: "idle", Enabled: true}},
		},
	}}
	var rendered strings.Builder
	if err := templates["vms"].ExecuteTemplate(&rendered, "content", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	if strings.Contains(body, "/hosts/down/vms/new") || strings.Count(body, "/hosts/idle/vms/new") != 2 {
		t.Fatalf("create links followed an unreachable host")
	}
}

func TestClusterPageNamesUnmigratableHost(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	checked := time.Now()
	page := pageData{Title: "cluster", CSRF: "csrf", User: &store.User{Role: "admin"}, Data: map[string]any{
		"Suggestion": cluster.Decision{Reason: "可达主机不能接收迁移"},
		"Hosts":      []store.Host{{ID: "local", Name: "local", Enabled: true}},
		"Trends":     map[string]hostCapacityTrend{},
		"Health": map[string]store.HostHealth{
			"local": {HostID: "local", Reachable: true, CPUPercent: 4, MemPercent: 8, RunningVMs: 1, CheckedAt: checked},
		},
		"Exclusions": map[string]string{"local": "不可接收迁移"},
	}}
	var rendered strings.Builder
	if err := templates["cluster"].ExecuteTemplate(&rendered, "content", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	if !strings.Contains(body, "不可接收迁移") || strings.Contains(body, ">4%<") && strings.Contains(body, "<span class=\"muted\">-</span>") {
		t.Fatalf("exclusion missing or unnamed dash remains: %s", body)
	}
}

func TestClusterPageNamesRecoveredHost(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	checked := time.Now()
	page := pageData{Title: "cluster", CSRF: "csrf", User: &store.User{Role: "admin"}, Data: map[string]any{
		"Suggestion": cluster.Decision{HostID: "back", HostName: "back", Reason: "刚恢复且负载更低，均衡放置：back 的 CPU 与内存余量最大"},
		"Hosts":      []store.Host{{ID: "back", Name: "back", Enabled: true}, {ID: "steady", Name: "steady", Enabled: true}},
		"Trends":     map[string]hostCapacityTrend{},
		"Health": map[string]store.HostHealth{
			"back":   {HostID: "back", Reachable: true, Recovered: true, CPUPercent: 10, MemPercent: 10, RunningVMs: 1, CheckedAt: checked},
			"steady": {HostID: "steady", Reachable: true, CPUPercent: 10, MemPercent: 10, RunningVMs: 1, CheckedAt: checked},
		},
		"Exclusions": map[string]string{},
	}}
	var rendered strings.Builder
	if err := templates["cluster"].ExecuteTemplate(&rendered, "content", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	if !strings.Contains(body, "刚恢复且负载更低") || strings.Count(body, ">刚恢复<") != 1 {
		t.Fatalf("recovered host was not named in status and reason: %s", body)
	}
	steady := body[strings.Index(body, ">steady<"):]
	if strings.Contains(steady[:strings.Index(steady, "</tr>")], ">刚恢复<") {
		t.Fatal("steady row includes the recovered label")
	}
}
