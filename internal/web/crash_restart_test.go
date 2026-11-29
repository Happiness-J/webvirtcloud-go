package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

func TestCrashWillNotRestart(t *testing.T) {
	restart := `<domain><on_crash>restart</on_crash></domain>`
	destroy := `<domain><on_crash>destroy</on_crash></domain>`
	missing := `<domain><name>web</name></domain>`
	if crashWillNotRestart(restart) {
		t.Fatal("restart was marked")
	}
	if crashWillNotRestart("") {
		t.Fatal("an unreadable definition was marked")
	}
	if crashWillNotRestart("<domain>") {
		t.Fatal("broken XML was marked")
	}
	if !crashWillNotRestart(destroy) {
		t.Fatal("destroy was not marked")
	}
	if !crashWillNotRestart(missing) {
		t.Fatal("a missing on_crash was not marked")
	}
	for _, action := range []string{"preserve", "rename-restart", "coredump-destroy", "coredump-restart"} {
		xmlText := `<domain><on_crash>` + action + `</on_crash></domain>`
		if !crashWillNotRestart(xmlText) {
			t.Fatalf("%s was not marked", action)
		}
	}
}

func TestVMListRendersCrashNoRestart(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vms", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Groups":   []vmGroup{{Host: store.Host{ID: "host", Name: "compute"}, Domains: []libvirt.Domain{{Name: "web", State: "shutoff", Autostart: "disable"}}}},
		"Unbacked": map[string]bool{}, "NoAgent": map[string]bool{}, "NoAddress": map[string]bool{}, "NoCurrent": map[string]bool{}, "BootMenu": map[string]bool{}, "EmptyCDROM": map[string]bool{}, "NoMemory": map[string]bool{}, "NoWatchdog": map[string]bool{}, "NoNUMA": map[string]bool{}, "NoRNG": map[string]bool{}, "Exposed": map[string]bool{},
		"CrashNoRestart": map[string]bool{"host/web": true},
	}}
	var rendered strings.Builder
	if err := templates["vms"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	if strings.Count(body, "崩溃后不重启") < 2 || !strings.Contains(body, "也不改崩溃动作") {
		t.Fatal("marker missing")
	}
}
