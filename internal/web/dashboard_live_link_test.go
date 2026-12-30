package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

func TestDashboardVMViewsKeepHostLink(t *testing.T) {
	got := dashboardVMViews("host-1", []libvirt.DomainResourceStats{{Name: "guest one", State: "running"}})
	if len(got) != 1 || got[0].HostID != "host-1" || got[0].Name != "guest one" {
		t.Fatalf("views = %+v", got)
	}
}

func TestDashboardLiveCardLinksToVM(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "dash", CSRF: "csrf", User: &store.User{Role: "admin"}, Data: dashboardData{
		Live: []dashboardHostLive{{
			Host:    store.Host{ID: "host-1", Name: "compute"},
			Domains: []dashboardVMLive{{HostID: "host-1", Name: "guest one", State: "running", CPU: "累计 1s", Memory: "1%", Disk: "虚拟容量 1 GiB"}},
		}},
		Stats: store.QueueStats{},
	}}
	var rendered strings.Builder
	if err := templates["dashboard"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	if !strings.Contains(body, `href="/hosts/host-1/vms/guest%20one"`) {
		t.Fatalf("live card did not link the VM name: %s", body)
	}
	for _, want := range []string{
		`<dd class="cpu"><number-flow data-value="累计 1s">累计 1s</number-flow></dd>`,
		`<dd class="memory"><number-flow data-value="1%">1%</number-flow></dd>`,
		`<dd class="disk"><number-flow data-value="虚拟容量 1 GiB">虚拟容量 1 GiB</number-flow></dd>`,
		`<dd class="net"><number-flow data-value="等待下一次采样">等待下一次采样</number-flow></dd>`,
		`<number-flow data-value="0">0</number-flow>%`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("live card metric missing %s", want)
		}
	}
}

func TestDashboardMemoryRequiresGuestReport(t *testing.T) {
	got := dashboardVMViews("host-1", []libvirt.DomainResourceStats{{
		Name: "guest", State: "running", BalloonMaximum: 128 << 10, BalloonRSS: 45 << 10,
	}})
	if len(got) != 1 || got[0].Memory != "客户机未报告实际内存" || got[0].Usage != 0 {
		t.Fatalf("rss treated as guest memory: %+v", got)
	}
	reported := dashboardVMViews("host-1", []libvirt.DomainResourceStats{{
		Name: "guest", State: "running", BalloonMaximum: 128 << 10,
		BalloonAvailable: 128 << 10, BalloonUnused: 83 << 10,
	}})
	if len(reported) != 1 || reported[0].Usage != 35 || !strings.Contains(reported[0].Memory, "35%") {
		t.Fatalf("guest report = %+v", reported)
	}
}

func TestDashboardReadFailureDoesNotClaimNoVMs(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "dash", CSRF: "csrf", User: &store.User{Role: "admin"}, Data: dashboardData{
		Live: []dashboardHostLive{{
			Host:    store.Host{ID: "host-1", Name: "compute"},
			Warning: "实时资源读取失败",
		}},
	}}
	var rendered strings.Builder
	if err := templates["dashboard"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	if !strings.Contains(body, "实时资源读取失败") || strings.Contains(body, "没有正在运行的虚拟机") {
		t.Fatalf("failed read still looks empty: %s", body)
	}
}
