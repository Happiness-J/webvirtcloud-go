package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

func TestPoweroffWillNotRestart(t *testing.T) {
	restart := `<domain><on_poweroff>restart</on_poweroff></domain>`
	destroy := `<domain><on_poweroff>destroy</on_poweroff></domain>`
	missing := `<domain><name>web</name></domain>`
	if poweroffWillNotRestart(restart) {
		t.Fatal("restart was marked")
	}
	if poweroffWillNotRestart("") {
		t.Fatal("an unreadable definition was marked")
	}
	if poweroffWillNotRestart("<domain>") {
		t.Fatal("broken XML was marked")
	}
	if !poweroffWillNotRestart(destroy) {
		t.Fatal("destroy was not marked")
	}
	if !poweroffWillNotRestart(missing) {
		t.Fatal("a missing on_poweroff was not marked")
	}
	for _, action := range []string{"preserve", "rename-restart"} {
		xmlText := `<domain><on_poweroff>` + action + `</on_poweroff></domain>`
		if !poweroffWillNotRestart(xmlText) {
			t.Fatalf("%s was not marked", action)
		}
	}
}

func TestVMListRendersPoweroffNoRestart(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vms", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Groups":   []vmGroup{{Host: store.Host{ID: "host", Name: "compute"}, Domains: []libvirt.Domain{{Name: "web", State: "shutoff", Autostart: "disable"}}}},
		"Unbacked": map[string]bool{}, "NoAgent": map[string]bool{}, "NoAddress": map[string]bool{}, "NoCurrent": map[string]bool{}, "BootMenu": map[string]bool{}, "EmptyCDROM": map[string]bool{}, "NoMemory": map[string]bool{}, "NoWatchdog": map[string]bool{}, "NoNUMA": map[string]bool{}, "NoRNG": map[string]bool{}, "CrashNoRestart": map[string]bool{}, "NoPanic": map[string]bool{}, "Exposed": map[string]bool{},
		"PoweroffNoRestart": map[string]bool{"host/web": true},
	}}
	var rendered strings.Builder
	if err := templates["vms"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	if strings.Count(body, "关机后不重启") < 2 || !strings.Contains(body, "也不改关机动作") {
		t.Fatal("marker missing")
	}
}
