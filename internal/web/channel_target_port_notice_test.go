package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestChannelsWithoutTargetPort(t *testing.T) {
	if channelsWithoutTargetPort(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a channel was marked")
	}
	if channelsWithoutTargetPort(`<domain><devices><channel type="unix"></channel></devices></domain>`) {
		t.Fatal("channel without a target element was marked")
	}
	if channelsWithoutTargetPort(`<domain><devices><channel type="unix"><target type="virtio" name="org.qemu.guest_agent.0"></target></channel></devices></domain>`) {
		t.Fatal("omitted port was marked")
	}
	if !channelsWithoutTargetPort(`<domain><devices><channel type="unix"><target type="virtio" port=""></target></channel></devices></domain>`) {
		t.Fatal("blank port was not marked")
	}
	if !channelsWithoutTargetPort(`<domain><devices><channel type="pty"><target port="  "></target></channel></devices></domain>`) {
		t.Fatal("padded blank port was not marked")
	}
	for _, value := range []string{"-1", "1.5", "other"} {
		if !channelsWithoutTargetPort(`<domain><devices><channel type="spicevmc"><target port="` + value + `"></target></channel></devices></domain>`) {
			t.Fatalf("port %q was not marked", value)
		}
	}
	for _, value := range []string{"0", "1", " 2 "} {
		if channelsWithoutTargetPort(`<domain><devices><channel type="unix"><target type="guestfwd" port="` + value + `"></target></channel></devices></domain>`) {
			t.Fatalf("non-negative port %q was marked", value)
		}
	}
	if !channelsWithoutTargetPort(`<domain><devices><channel type="unix"><target port="1"></target></channel><channel type="pty"><target port="no"></target></channel></devices></domain>`) {
		t.Fatal("a second channel with an invalid port was not marked")
	}
	if channelsWithoutTargetPort("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if channelsWithoutTargetPort("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingChannelTargetPort(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingChannelTargetPort": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingchanneltargetport", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明通道目标端口", "port", "非负整数", "不改通道", "data-tip", "没有写明 virtio 通道目标类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingchanneltargetport", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "通道目标端口已写明或已省略") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
