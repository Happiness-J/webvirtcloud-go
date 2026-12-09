package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestChannelsWithoutSourceMode(t *testing.T) {
	if channelsWithoutSourceMode(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a channel was marked")
	}
	if channelsWithoutSourceMode(`<domain><devices><channel type="unix"></channel></devices></domain>`) {
		t.Fatal("channel without a source was marked")
	}
	if !channelsWithoutSourceMode(`<domain><devices><channel type="unix"><source></source></channel></devices></domain>`) {
		t.Fatal("source without a mode was not marked")
	}
	if !channelsWithoutSourceMode(`<domain><devices><channel type="unix"><source mode=""></source></channel></devices></domain>`) {
		t.Fatal("blank mode was not marked")
	}
	if !channelsWithoutSourceMode(`<domain><devices><channel type="unix"><source mode="  "></source></channel></devices></domain>`) {
		t.Fatal("padded blank mode was not marked")
	}
	if !channelsWithoutSourceMode(`<domain><devices><channel type="unix"><source mode="client"></source></channel></devices></domain>`) {
		t.Fatal("unknown mode was not marked")
	}
	for _, value := range []string{"bind", "connect", "server", " Bind "} {
		if channelsWithoutSourceMode(`<domain><devices><channel type="unix"><source mode="` + value + `"></source></channel></devices></domain>`) {
			t.Fatalf("known mode %q was marked", value)
		}
	}
	if !channelsWithoutSourceMode(`<domain><devices><channel type="unix"><source mode="bind"></source></channel><channel type="unix"><source mode="other"></source></channel></devices></domain>`) {
		t.Fatal("a second channel with an invalid mode was not marked")
	}
	if channelsWithoutSourceMode("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if channelsWithoutSourceMode("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingChannelSourceMode(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingChannelSourceMode": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingchannelsourcemode", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明通道来源模式", "mode", "bind", "server", "不改通道", "data-tip", "没有写明 virtio 通道来源"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingchannelsourcemode", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "来源模式已写明") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
