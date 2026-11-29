package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

func TestLockWillNotRestart(t *testing.T) {
	restart := `<domain><on_lockfailure>restart</on_lockfailure></domain>`
	poweroff := `<domain><on_lockfailure>poweroff</on_lockfailure></domain>`
	missing := `<domain><name>web</name></domain>`
	if lockWillNotRestart(restart) {
		t.Fatal("restart was marked")
	}
	if lockWillNotRestart("") {
		t.Fatal("an unreadable definition was marked")
	}
	if lockWillNotRestart("<domain>") {
		t.Fatal("broken XML was marked")
	}
	if !lockWillNotRestart(poweroff) {
		t.Fatal("poweroff was not marked")
	}
	if !lockWillNotRestart(missing) {
		t.Fatal("a missing on_lockfailure was not marked")
	}
	for _, action := range []string{"pause", "ignore"} {
		xmlText := `<domain><on_lockfailure>` + action + `</on_lockfailure></domain>`
		if !lockWillNotRestart(xmlText) {
			t.Fatalf("%s was not marked", action)
		}
	}
}

func TestVMListRendersLockNoRestart(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vms", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Groups":   []vmGroup{{Host: store.Host{ID: "host", Name: "compute"}, Domains: []libvirt.Domain{{Name: "web", State: "shutoff", Autostart: "disable"}}}},
		"Unbacked": map[string]bool{}, "NoAgent": map[string]bool{}, "NoAddress": map[string]bool{}, "NoCurrent": map[string]bool{}, "BootMenu": map[string]bool{}, "EmptyCDROM": map[string]bool{}, "NoMemory": map[string]bool{}, "NoWatchdog": map[string]bool{}, "NoNUMA": map[string]bool{}, "NoRNG": map[string]bool{}, "Exposed": map[string]bool{},
		"LockNoRestart": map[string]bool{"host/web": true},
	}}
	var rendered strings.Builder
	if err := templates["vms"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	if strings.Count(body, "锁屏失败后不启动") < 2 || !strings.Contains(body, "也不改锁屏动作") {
		t.Fatal("marker missing")
	}
}
