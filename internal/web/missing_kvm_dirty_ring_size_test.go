package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingKVMDirtyRingSize(t *testing.T) {
	if !missingKVMDirtyRingSize(`<domain><features><kvm><dirty-ring state="on"/></kvm></features></domain>`) {
		t.Fatal("dirty-ring on without size was not marked")
	}
	if !missingKVMDirtyRingSize(`<domain><features><kvm><dirty-ring state="ON" size=""/></kvm></features></domain>`) {
		t.Fatal("uppercase dirty-ring on with blank size was not marked")
	}
	if !missingKVMDirtyRingSize(`<domain><features><kvm><dirty-ring state=" on " size="  "/></kvm></features></domain>`) {
		t.Fatal("padded dirty-ring on with blank size was not marked")
	}
	if !missingKVMDirtyRingSize(`<domain><features><kvm><pv-ipi state="on"/><dirty-ring state="on"/></kvm></features></domain>`) {
		t.Fatal("pv-ipi on with dirty-ring missing size was not marked")
	}
	if missingKVMDirtyRingSize(`<domain><features><kvm><dirty-ring state="on" size="4096"/></kvm></features></domain>`) {
		t.Fatal("dirty-ring on with size was marked")
	}
	if missingKVMDirtyRingSize(`<domain><features><kvm><dirty-ring state="ON" size=" 4096 "/></kvm></features></domain>`) {
		t.Fatal("padded size was marked")
	}
	if missingKVMDirtyRingSize(`<domain><features><kvm><dirty-ring state="off"/></kvm></features></domain>`) {
		t.Fatal("dirty-ring off without size was marked")
	}
	if missingKVMDirtyRingSize(`<domain><features><kvm><dirty-ring state="off" size=""/></kvm></features></domain>`) {
		t.Fatal("dirty-ring off with blank size was marked")
	}
	if missingKVMDirtyRingSize(`<domain><features><kvm><dirty-ring/></kvm></features></domain>`) {
		t.Fatal("dirty-ring without state on was marked")
	}
	if missingKVMDirtyRingSize(`<domain><features><kvm><pv-ipi state="on"/></kvm></features></domain>`) {
		t.Fatal("kvm without dirty-ring was marked")
	}
	if missingKVMDirtyRingSize(`<domain><features></features></domain>`) {
		t.Fatal("empty features were marked")
	}
	if missingKVMDirtyRingSize(`<domain></domain>`) {
		t.Fatal("missing features were marked")
	}
	if missingKVMDirtyRingSize("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if missingKVMDirtyRingSize("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingKVMDirtyRingSize(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingKVMDirtyRingSize": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingkvmdirtyringsize", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"KVM 脏页环没有写明大小", "size", "on", "不改特性", "data-tip", "默认", "脏页环"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingkvmdirtyringsize", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "大小已写明") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
