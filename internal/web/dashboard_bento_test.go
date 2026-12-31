package web

import (
	"os"
	"strings"
	"testing"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

func TestDashboardVMCountsSkipsUnreadHosts(t *testing.T) {
	groups := []vmGroup{{
		Host: store.Host{ID: "host"},
		Domains: []libvirt.Domain{
			{Name: "web", State: "running"},
			{Name: "db", State: "shut off"},
		},
	}, {
		Host: store.Host{ID: "down"}, Err: "连接失败",
		Domains: []libvirt.Domain{{Name: "hidden", State: "running"}},
	}}
	total, running := dashboardVMCounts(groups)
	if total != 2 || running != 1 {
		t.Fatalf("counts = %d running %d", total, running)
	}
}

func TestDashboardRendersBento(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "dashboard", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: dashboardData{
		HostCount: 2, VMCount: 4, RunningVMCount: 3,
		Stats:              store.QueueStats{Queued: 1, Running: 2},
		UnreachableRunning: []unreachableRunningHost{{HostID: "down", HostName: "计算甲", Running: 1}},
		StaleProbes:        []staleProbeHost{{HostID: "old", HostName: "计算乙", When: "早于一天"}},
		FullPools:          []nearlyFullPool{{HostID: "old", HostName: "计算乙", Name: "default", Free: "1 GiB"}},
	}}
	var rendered strings.Builder
	if err := templates["dashboard"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{`class="bento"`, "运行中", ">4<", ">3<", ">2<", "失联仍在运行", "探活已过期", "存储将满", `href="/vms"`, `href="/jobs"`} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s", want)
		}
	}
	if strings.Contains(body, "<style>") {
		t.Fatal("dashboard kept an inline style block")
	}
	style, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	css := string(style)
	for _, want := range []string{
		`.bento-card { display: flex; flex-direction: column; gap: 8px; min-width: 0; grid-column: span 3; padding: 16px 18px; background: var(--panel-2);`,
		`.monitor-kpi { min-width: 0; display: grid; gap: 6px; align-content: start; background: var(--panel-2); box-shadow: none; }`,
	} {
		if !strings.Contains(css, want) {
			t.Fatalf("missing %s", want)
		}
	}
}
