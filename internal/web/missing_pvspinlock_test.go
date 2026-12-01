package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingPVSpinlock(t *testing.T) {
	if !missingPVSpinlock(`<domain><features><acpi state="on"/></features></domain>`) {
		t.Fatal("features without pvspinlock were not marked")
	}
	if !missingPVSpinlock(`<domain><features><pvspinlock/></features></domain>`) {
		t.Fatal("pvspinlock without state was not marked")
	}
	if !missingPVSpinlock(`<domain><features><pvspinlock state="off"/></features></domain>`) {
		t.Fatal("pvspinlock off was not marked")
	}
	if !missingPVSpinlock(`<domain><features><pvspinlock state=" OFF "/></features></domain>`) {
		t.Fatal("padded pvspinlock off was not marked")
	}
	if !missingPVSpinlock(`<domain><features><hyperv><spinlocks state="on" retries="8191"/></hyperv><pvspinlock state="off"/></features></domain>`) {
		t.Fatal("hyperv spinlocks on with pvspinlock off was not marked")
	}
	if !missingPVSpinlock(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingPVSpinlock(`<domain></domain>`) {
		t.Fatal("missing features were not marked")
	}
	if missingPVSpinlock(`<domain><features><pvspinlock state="on"/></features></domain>`) {
		t.Fatal("pvspinlock on was marked")
	}
	if missingPVSpinlock(`<domain><features><acpi state="off"/><pvspinlock state="ON"/><hyperv><spinlocks state="off"/></hyperv></features></domain>`) {
		t.Fatal("uppercase pvspinlock on was marked")
	}
	if missingPVSpinlock(`<domain><features><pvspinlock state=" on "/></features></domain>`) {
		t.Fatal("padded pvspinlock on was marked")
	}
	if missingPVSpinlock("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if missingPVSpinlock("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingPVSpinlock(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingPVSpinlock": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingpvspinlock", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开半虚拟自旋锁", "pvspinlock", "on", "不改特性", "data-tip", "退出到宿主机", "Hyper-V 自旋锁"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingpvspinlock", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已写成 on") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
