package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

func TestNoPanicKeepsGuestsWithoutPanicDevice(t *testing.T) {
	withPanic := `<domain><devices><panic model="isa"/></devices></domain>`
	virtio := `<domain><devices><panic model="pvpanic"><address type="virtio-serial"/></panic></devices></domain>`
	without := `<domain><devices><watchdog model="i6300esb" action="reset"/></devices></domain>`
	if noPanic(withPanic) || noPanic(virtio) {
		t.Fatal("a panic device was marked")
	}
	if noPanic("") {
		t.Fatal("an unreadable definition was marked")
	}
	if noPanic("<domain>") {
		t.Fatal("broken XML was marked")
	}
	if !noPanic(without) {
		t.Fatal("a definition without a panic device was not marked")
	}
}

func TestVMListRendersNoPanic(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vms", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Groups":   []vmGroup{{Host: store.Host{ID: "host", Name: "compute"}, Domains: []libvirt.Domain{{Name: "web", State: "shutoff", Autostart: "disable"}}}},
		"Unbacked": map[string]bool{}, "NoAgent": map[string]bool{}, "NoAddress": map[string]bool{}, "NoCurrent": map[string]bool{}, "BootMenu": map[string]bool{}, "EmptyCDROM": map[string]bool{}, "NoMemory": map[string]bool{}, "NoWatchdog": map[string]bool{}, "NoNUMA": map[string]bool{}, "NoRNG": map[string]bool{}, "CrashNoRestart": map[string]bool{}, "Exposed": map[string]bool{},
		"NoPanic": map[string]bool{"host/web": true},
	}}
	var rendered strings.Builder
	if err := templates["vms"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	if strings.Count(body, "没有 panic 设备") < 2 || !strings.Contains(body, "也不添加 panic 设备") {
		t.Fatal("marker missing")
	}
}
