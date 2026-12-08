package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestChannelsWithoutTargetName(t *testing.T) {
	if channelsWithoutTargetName(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a channel was marked")
	}
	if !channelsWithoutTargetName(`<domain><devices><channel type="unix"><target type="virtio"/></channel></devices></domain>`) {
		t.Fatal("channel without a target name was not marked")
	}
	if !channelsWithoutTargetName(`<domain><devices><channel type="spicevmc"><target type="virtio" name="  "/></channel></devices></domain>`) {
		t.Fatal("blank target name was not marked")
	}
	if !channelsWithoutTargetName(`<domain><devices><channel type="pty"></channel></devices></domain>`) {
		t.Fatal("channel without a target was not marked")
	}
	if channelsWithoutTargetName(`<domain><devices><channel type="unix"><target type="virtio" name="org.qemu.guest_agent.0"/></channel></devices></domain>`) {
		t.Fatal("named target was marked")
	}
	if channelsWithoutTargetName(`<domain><devices><channel type="spicevmc"><target type="guestfwd" name="com.redhat.spice.0"/></channel></devices></domain>`) {
		t.Fatal("named non-virtio target was marked")
	}
	if !channelsWithoutTargetName(`<domain><devices><channel type="unix"><target type="virtio" name="org.qemu.guest_agent.0"/></channel><channel type="pty"><target type="virtio"/></channel></devices></domain>`) {
		t.Fatal("one unnamed target among named targets was not marked")
	}
	if channelsWithoutTargetName(`<domain><devices><console type="pty"><target type="virtio"/></console></devices></domain>`) {
		t.Fatal("console target was marked as a channel")
	}
	if channelsWithoutTargetName("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if channelsWithoutTargetName("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingChannelTargetName(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingChannelTargetNames": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingchanneltargetname", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 virtio 通道目标名称", "target name", "不改通道", "data-tip", "没有写明 virtio 通道名称", "客户机侧名称"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingchanneltargetname", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有通道，但没有填写 target name") {
		t.Fatal("empty data rendered the missing notice")
	}
}
