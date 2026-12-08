package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestChannelsWithoutTargetType(t *testing.T) {
	if channelsWithoutTargetType(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a channel was marked")
	}
	if !channelsWithoutTargetType(`<domain><devices><channel type="unix"><source mode="bind" path="/tmp/agent"/></channel></devices></domain>`) {
		t.Fatal("channel without a target type was not marked")
	}
	if !channelsWithoutTargetType(`<domain><devices><channel type="unix"><target type="  " name="org.qemu.guest_agent.0"/></channel></devices></domain>`) {
		t.Fatal("blank target type was not marked")
	}
	if !channelsWithoutTargetType(`<domain><devices><channel type="unix"><target type="other" name="org.qemu.guest_agent.0"/></channel></devices></domain>`) {
		t.Fatal("unknown target type was not marked")
	}
	for _, kind := range []string{"virtio", "guestfwd", "xen"} {
		if channelsWithoutTargetType(`<domain><devices><channel type="unix"><target type="` + kind + `" name="org.qemu.guest_agent.0"/></channel></devices></domain>`) {
			t.Fatalf("%s was marked", kind)
		}
	}
	if !channelsWithoutTargetType(`<domain><devices><channel type="unix"><target type="virtio" name="org.qemu.guest_agent.0"/></channel><channel type="spicevmc"></channel></devices></domain>`) {
		t.Fatal("one unset target type among known types was not marked")
	}
	if channelsWithoutTargetType(`<domain><devices><serial type="pty"><target type="isa-serial"/></serial></devices></domain>`) {
		t.Fatal("serial without a channel was marked")
	}
	if channelsWithoutTargetType("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if channelsWithoutTargetType("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingChannelTargetType(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingChannelTargetType": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingchanneltargettype", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 virtio 通道目标类型", "target type", "guestfwd", "不改通道", "data-tip", "没有写明 virtio 通道名称"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingchanneltargettype", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有通道，但没有把 target type") {
		t.Fatal("empty data rendered the missing notice")
	}
}
