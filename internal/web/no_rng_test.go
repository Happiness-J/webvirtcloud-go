package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

func TestNoRNGKeepsGuestsWithoutVirtioRNG(t *testing.T) {
	withRNG := `<domain><devices><rng model="virtio"/></devices></domain>`
	without := `<domain><devices><watchdog model="i6300esb" action="reset"/></devices></domain>`
	if noRNG(withRNG) {
		t.Fatal("a virtio RNG was marked")
	}
	if noRNG("") {
		t.Fatal("an unreadable definition was marked")
	}
	if noRNG("<domain>") {
		t.Fatal("broken XML was marked")
	}
	if !noRNG(without) {
		t.Fatal("a definition without virtio RNG was not marked")
	}
}

func TestVMListRendersNoRNG(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vms", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Groups":   []vmGroup{{Host: store.Host{ID: "host", Name: "compute"}, Domains: []libvirt.Domain{{Name: "web", State: "shutoff", Autostart: "disable"}}}},
		"Unbacked": map[string]bool{}, "NoAgent": map[string]bool{}, "NoAddress": map[string]bool{}, "NoCurrent": map[string]bool{}, "BootMenu": map[string]bool{}, "EmptyCDROM": map[string]bool{}, "NoMemory": map[string]bool{}, "NoWatchdog": map[string]bool{}, "NoNUMA": map[string]bool{}, "Exposed": map[string]bool{},
		"NoRNG": map[string]bool{"host/web": true},
	}}
	var rendered strings.Builder
	if err := templates["vms"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	if strings.Count(body, "没有随机数设备") < 2 || !strings.Contains(body, "也不添加随机数设备") {
		t.Fatal("marker missing")
	}
}
