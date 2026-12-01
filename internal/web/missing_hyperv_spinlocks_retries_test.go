package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingHyperVSpinlocksRetries(t *testing.T) {
	if !missingHyperVSpinlocksRetries(`<domain><features><hyperv><spinlocks state="on"/></hyperv></features></domain>`) {
		t.Fatal("spinlocks on without retries was not marked")
	}
	if !missingHyperVSpinlocksRetries(`<domain><features><hyperv><spinlocks state="ON" retries=""/></hyperv></features></domain>`) {
		t.Fatal("uppercase spinlocks on with blank retries was not marked")
	}
	if !missingHyperVSpinlocksRetries(`<domain><features><hyperv><spinlocks state=" on " retries="  "/></hyperv></features></domain>`) {
		t.Fatal("padded spinlocks on with blank retries was not marked")
	}
	if !missingHyperVSpinlocksRetries(`<domain><features><hyperv><relaxed state="on"/><spinlocks state="on"/></hyperv></features></domain>`) {
		t.Fatal("relaxed on with spinlocks missing retries was not marked")
	}
	if missingHyperVSpinlocksRetries(`<domain><features><hyperv><spinlocks state="on" retries="8191"/></hyperv></features></domain>`) {
		t.Fatal("spinlocks on with retries was marked")
	}
	if missingHyperVSpinlocksRetries(`<domain><features><hyperv><spinlocks state="ON" retries=" 4096 "/></hyperv></features></domain>`) {
		t.Fatal("padded retries was marked")
	}
	if missingHyperVSpinlocksRetries(`<domain><features><hyperv><spinlocks state="off"/></hyperv></features></domain>`) {
		t.Fatal("spinlocks off without retries was marked")
	}
	if missingHyperVSpinlocksRetries(`<domain><features><hyperv><spinlocks state="off" retries=""/></hyperv></features></domain>`) {
		t.Fatal("spinlocks off with blank retries was marked")
	}
	if missingHyperVSpinlocksRetries(`<domain><features><hyperv><spinlocks/></hyperv></features></domain>`) {
		t.Fatal("spinlocks without state on was marked")
	}
	if missingHyperVSpinlocksRetries(`<domain><features><hyperv><relaxed state="on"/></hyperv></features></domain>`) {
		t.Fatal("hyperv without spinlocks was marked")
	}
	if missingHyperVSpinlocksRetries(`<domain><features></features></domain>`) {
		t.Fatal("empty features were marked")
	}
	if missingHyperVSpinlocksRetries(`<domain></domain>`) {
		t.Fatal("missing features were marked")
	}
	if missingHyperVSpinlocksRetries("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if missingHyperVSpinlocksRetries("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHyperVSpinlocksRetries(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHyperVSpinlocksRetries": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervspinlocksretries", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"Hyper-V 自旋锁没有写明重试次数", "retries", "on", "不改特性", "data-tip", "默认", "自旋锁"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervspinlocksretries", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "重试次数已写明") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
