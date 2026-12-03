package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingEmulatorSchedShares(t *testing.T) {
	if !missingEmulatorSchedShares(`<domain><cputune><shares>2048</shares></cputune></domain>`) {
		t.Fatal("domain shares without emulatorsched shares were not marked")
	}
	if !missingEmulatorSchedShares(`<domain><cputune><emulatorsched scheduler="fifo" priority="1"/></cputune></domain>`) {
		t.Fatal("scheduler without shares was not marked")
	}
	if !missingEmulatorSchedShares(`<domain><cputune><shares>2048</shares><emulatorsched scheduler="rr"/></cputune></domain>`) {
		t.Fatal("domain shares and scheduler without emulatorsched shares were not marked")
	}
	if !missingEmulatorSchedShares(`<domain><cputune><emulatorsched shares="  "/></cputune></domain>`) {
		t.Fatal("blank shares was not marked")
	}
	if missingEmulatorSchedShares(`<domain><cputune><emulatorsched scheduler="fifo" shares="1024"/></cputune></domain>`) {
		t.Fatal("emulatorsched shares was marked")
	}
	if missingEmulatorSchedShares(`<domain><cputune><emulatorsched shares="512"/></cputune></domain>`) {
		t.Fatal("shares alone was marked")
	}
	if missingEmulatorSchedShares(`<domain><cputune><shares>2048</shares><emulatorsched scheduler="rr" shares="256"/></cputune></domain>`) {
		t.Fatal("emulatorsched shares beside domain shares and a scheduler was marked")
	}
	if missingEmulatorSchedShares("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingEmulatorSchedShares("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingEmulatorSchedShares(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingEmulatorSchedShares": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingemulatorschedshares", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明仿真线程调度份额", "cputune", "emulatorsched", "shares", "默认份额", "不改 CPU", "data-tip", "CPU 没有写明调度份额", "没有写明仿真线程调度策略"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingemulatorschedshares", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机没有填写") {
		t.Fatal("empty data rendered the missing notice")
	}
}
