package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestChannelsWithoutSource(t *testing.T) {
	if channelsWithoutSource(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a channel was marked")
	}
	if !channelsWithoutSource(`<domain><devices><channel><target type="virtio" name="org.qemu.guest_agent.0"></target></channel></devices></domain>`) {
		t.Fatal("channel without a source type was not marked")
	}
	if !channelsWithoutSource(`<domain><devices><channel type="  "><target type="virtio" name="org.qemu.guest_agent.0"></target></channel></devices></domain>`) {
		t.Fatal("blank source type was not marked")
	}
	if !channelsWithoutSource(`<domain><devices><channel type="other"><target type="virtio" name="org.qemu.guest_agent.0"></target></channel></devices></domain>`) {
		t.Fatal("unknown source type was not marked")
	}
	for _, kind := range []string{"pty", "unix", "spicevmc", "spiceport", "qemu-vdagent"} {
		if channelsWithoutSource(`<domain><devices><channel type="` + kind + `"><target type="virtio" name="org.qemu.guest_agent.0"></target></channel></devices></domain>`) {
			t.Fatalf("%s was marked", kind)
		}
	}
	if !channelsWithoutSource(`<domain><devices><channel type="unix"><target type="virtio" name="org.qemu.guest_agent.0"></target></channel><channel><target type="guestfwd"></target></channel></devices></domain>`) {
		t.Fatal("one unset source among known sources was not marked")
	}
	if channelsWithoutSource(`<domain><devices><channel type="unix"></channel></devices></domain>`) {
		t.Fatal("known source without a target type was marked")
	}
	if channelsWithoutSource("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if channelsWithoutSource("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingChannelSource(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingChannelSource": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingchannelsource", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 virtio 通道来源", "type", "unix", "spicevmc", "不改通道", "data-tip", "没有写明 virtio 通道目标类型", "没有写明 virtio 通道名称"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingchannelsource", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有通道，但没有把 type") {
		t.Fatal("empty data rendered the missing notice")
	}
}
