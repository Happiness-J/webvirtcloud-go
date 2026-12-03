package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestChannelsWithoutName(t *testing.T) {
	if channelsWithoutName(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a channel was marked")
	}
	if channelsWithoutName(`<domain><devices><channel type="unix"><target type="xen" name=""/></channel></devices></domain>`) {
		t.Fatal("non-virtio channel was marked")
	}
	if !channelsWithoutName(`<domain><devices><channel type="unix"><target type="virtio"/></channel></devices></domain>`) {
		t.Fatal("virtio channel without a name was not marked")
	}
	if !channelsWithoutName(`<domain><devices><channel type="unix"><target type="virtio" name="  "/></channel></devices></domain>`) {
		t.Fatal("blank name was not marked")
	}
	if channelsWithoutName(`<domain><devices><channel type="unix"><target type="virtio" name="org.qemu.guest_agent.0"/></channel></devices></domain>`) {
		t.Fatal("named virtio channel was marked")
	}
	if !channelsWithoutName(`<domain><devices><channel type="unix"><target type="virtio" name="org.qemu.guest_agent.0"/></channel><channel type="unix"><target type="virtio"/></channel></devices></domain>`) {
		t.Fatal("one unnamed virtio channel was not marked")
	}
	if channelsWithoutName("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if channelsWithoutName("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingChannelName(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingChannelNames": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingchannelname", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 virtio 通道名称", "target", "不改通道", "data-tip", "没有 virtio 串口通道"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingchannelname", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有 virtio 通道") {
		t.Fatal("empty data rendered the missing notice")
	}
}
