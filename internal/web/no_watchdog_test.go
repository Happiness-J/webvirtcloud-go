package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

func TestNoWatchdogKeepsOnlyRunningGuests(t *testing.T) {
	withDog := `<domain><devices><watchdog model="i6300esb" action="reset"/></devices></domain>`
	without := `<domain><devices><rng model="virtio"/></devices></domain>`
	if noWatchdog("shutoff", without) {
		t.Fatal("a shut-off VM was marked")
	}
	if noWatchdog("running", withDog) {
		t.Fatal("a configured watchdog was marked")
	}
	if noWatchdog("running", "") {
		t.Fatal("an unreadable definition was marked")
	}
	if !noWatchdog("running", without) {
		t.Fatal("a running VM without a watchdog was not marked")
	}
}

func TestVMListRendersNoWatchdog(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vms", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Groups":   []vmGroup{{Host: store.Host{ID: "host", Name: "compute"}, Domains: []libvirt.Domain{{Name: "web", State: "running", Autostart: "enable"}}}},
		"Unbacked": map[string]bool{}, "NoAgent": map[string]bool{}, "NoAddress": map[string]bool{}, "NoCurrent": map[string]bool{}, "BootMenu": map[string]bool{}, "EmptyCDROM": map[string]bool{}, "NoMemory": map[string]bool{}, "Exposed": map[string]bool{},
		"NoWatchdog": map[string]bool{"host/web": true},
	}}
	var rendered strings.Builder
	if err := templates["vms"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	if strings.Count(body, "没有看门狗") < 2 || !strings.Contains(body, "也不添加看门狗") {
		t.Fatal("marker missing")
	}
}
