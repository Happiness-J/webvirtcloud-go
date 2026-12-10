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
}
