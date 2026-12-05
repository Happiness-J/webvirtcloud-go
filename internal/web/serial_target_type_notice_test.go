package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestSerialsWithoutTargetType(t *testing.T) {
	if serialsWithoutTargetType(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a serial device was marked")
	}
	if !serialsWithoutTargetType(`<domain><devices><serial type="pty"></serial></devices></domain>`) {
		t.Fatal("serial without a target type was not marked")
	}
	if !serialsWithoutTargetType(`<domain><devices><serial type="pty"><target type="other"></target></serial></devices></domain>`) {
		t.Fatal("unknown target type was not marked")
	}
	for _, kind := range []string{"isa-serial", "usb-serial", "pci-serial", "system-serial"} {
		if serialsWithoutTargetType(`<domain><devices><serial type="pty"><target type="` + kind + `"></target></serial></devices></domain>`) {
			t.Fatalf("%s was marked", kind)
		}
	}
	if !serialsWithoutTargetType(`<domain><devices><channel type="unix"><target type="virtio" name="org.qemu.guest_agent.0"></target></channel><serial type="pty"></serial></devices></domain>`) {
		t.Fatal("virtio channel beside an untyped serial was not marked")
	}
	if serialsWithoutTargetType(`<domain><devices><channel type="unix"><target type="virtio" name="org.qemu.guest_agent.0"></target></channel></devices></domain>`) {
		t.Fatal("virtio channel without a serial device was marked")
	}
	if serialsWithoutTargetType("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if serialsWithoutTargetType("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingSerialTargetType(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingSerialTargetType": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingserialtargettype", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明串口目标类型", "target", "type", "不改串口", "data-tip", "没有 virtio 串口通道"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingserialtargettype", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有串口") {
		t.Fatal("empty data rendered the missing notice")
	}
}
