package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingIOThreadSchedShares(t *testing.T) {
	if !missingIOThreadSchedShares(`<domain><cputune><shares>2048</shares></cputune></domain>`) {
		t.Fatal("domain shares without iothreadsched shares were not marked")
	}
	if !missingIOThreadSchedShares(`<domain><cputune><iothreadsched iothreads="1" scheduler="fifo" priority="1"/></cputune></domain>`) {
		t.Fatal("scheduler without shares was not marked")
	}
	if !missingIOThreadSchedShares(`<domain><cputune><shares>2048</shares><iothreadsched iothreads="1-2" scheduler="rr"/></cputune></domain>`) {
		t.Fatal("domain shares and scheduler without iothreadsched shares were not marked")
	}
	if !missingIOThreadSchedShares(`<domain><cputune><iothreadsched shares="  "/></cputune></domain>`) {
		t.Fatal("blank shares was not marked")
	}
	if missingIOThreadSchedShares(`<domain><cputune><iothreadsched iothreads="1" scheduler="fifo" shares="1024"/></cputune></domain>`) {
		t.Fatal("iothreadsched shares was marked")
	}
	if missingIOThreadSchedShares(`<domain><cputune><iothreadsched shares="512"/></cputune></domain>`) {
		t.Fatal("shares alone was marked")
	}
	if missingIOThreadSchedShares(`<domain><cputune><shares>2048</shares><iothreadsched iothreads="1" scheduler="rr" shares="256"/></cputune></domain>`) {
		t.Fatal("iothreadsched shares beside domain shares and a scheduler was marked")
	}
	if missingIOThreadSchedShares("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingIOThreadSchedShares("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingIOThreadSchedShares(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingIOThreadSchedShares": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingiothreadschedshares", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 IO 线程调度份额", "cputune", "iothreadsched", "shares", "默认份额", "不改 CPU", "data-tip", "CPU 没有写明调度份额", "没有写明 IO 线程调度策略"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingiothreadschedshares", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机没有填写") {
		t.Fatal("empty data rendered the missing notice")
	}
}
