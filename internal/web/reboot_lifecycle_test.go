package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

func TestRebootWillNotRestart(t *testing.T) {
	restart := `<domain><on_reboot>restart</on_reboot></domain>`
	destroy := `<domain><on_reboot>destroy</on_reboot></domain>`
	missing := `<domain><name>web</name></domain>`
	if rebootWillNotRestart(restart) {
		t.Fatal("restart was marked")
	}
	if rebootWillNotRestart("") {
		t.Fatal("an unreadable definition was marked")
	}
	if rebootWillNotRestart("<domain>") {
		t.Fatal("broken XML was marked")
	}
	if !rebootWillNotRestart(destroy) {
		t.Fatal("destroy was not marked")
	}
	if !rebootWillNotRestart(missing) {
		t.Fatal("a missing on_reboot was not marked")
	}
	for _, action := range []string{"preserve", "rename-restart"} {
		xmlText := `<domain><on_reboot>` + action + `</on_reboot></domain>`
		if !rebootWillNotRestart(xmlText) {
			t.Fatalf("%s was not marked", action)
		}
	}
}

func TestVMListRendersRebootNoRestart(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vms", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Groups":   []vmGroup{{Host: store.Host{ID: "host", Name: "compute"}, Domains: []libvirt.Domain{{Name: "web", State: "shutoff", Autostart: "disable"}}}},
		"Unbacked": map[string]bool{}, "NoAgent": map[string]bool{}, "NoAddress": map[string]bool{}, "NoCurrent": map[string]bool{}, "BootMenu": map[string]bool{}, "EmptyCDROM": map[string]bool{}, "NoMemory": map[string]bool{}, "NoWatchdog": map[string]bool{}, "NoNUMA": map[string]bool{}, "NoRNG": map[string]bool{}, "CrashNoRestart": map[string]bool{}, "NoPanic": map[string]bool{}, "PoweroffNoRestart": map[string]bool{}, "Exposed": map[string]bool{},
		"RebootNoRestart": map[string]bool{"host/web": true},
	}}
	var rendered strings.Builder
	if err := templates["vms"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	if strings.Count(body, "重启后不启动") < 2 || !strings.Contains(body, "也不改重启动作") {
		t.Fatal("marker missing")
	}
}
