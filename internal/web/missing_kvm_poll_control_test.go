package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingKVMPollControl(t *testing.T) {
	if !missingKVMPollControl(`<domain><features><acpi state="on"/><apic state="on"/><kvm><poll-control state="off"/></kvm></features></domain>`) {
		t.Fatal("kvm poll-control left off was not marked")
	}
	if !missingKVMPollControl(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingKVMPollControl(`<domain></domain>`) {
		t.Fatal("missing features were not marked")
	}
	if !missingKVMPollControl(`<domain><features><kvm></kvm></features></domain>`) {
		t.Fatal("kvm without poll-control was not marked")
	}
	if !missingKVMPollControl(`<domain><features><kvm><hint-dedicated state="on"/></kvm></features></domain>`) {
		t.Fatal("kvm hint-dedicated without poll-control was not marked")
	}
	if !missingKVMPollControl(`<domain><features><hyperv><relaxed state="on"/></hyperv></features></domain>`) {
		t.Fatal("hyperv without kvm poll-control was not marked")
	}
	if !missingKVMPollControl(`<domain><features><kvm><poll-control state=" OFF "/></kvm></features></domain>`) {
		t.Fatal("padded kvm poll-control off was not marked")
	}
	if !missingKVMPollControl(`<domain><features><kvm><poll-control state="yes"/></kvm></features></domain>`) {
		t.Fatal("kvm poll-control written as yes was not marked")
	}
	if !missingKVMPollControl(`<domain><features><kvm><hint-dedicated state="on"/><poll-control state="off"/></kvm></features></domain>`) {
		t.Fatal("kvm hint-dedicated on with poll-control off was not marked")
	}
	if missingKVMPollControl(`<domain><features><apic state="off"/><kvm><hint-dedicated state="off"/><poll-control state="on"/></kvm><hyperv><relaxed state="off"/></hyperv></features></domain>`) {
		t.Fatal("kvm poll-control on was marked despite hint-dedicated and hyperv")
	}
	if missingKVMPollControl(`<domain><features><kvm><poll-control state="ON"/></kvm></features></domain>`) {
		t.Fatal("uppercase kvm poll-control on was marked")
	}
	if missingKVMPollControl("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if missingKVMPollControl("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingKVMPollControl(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingKVMPollControl": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingkvmpollcontrol", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开 KVM 轮询控制", "poll-control", "on", "不改特性", "data-tip", "空闲", "独占提示"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingkvmpollcontrol", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "KVM 轮询控制已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
