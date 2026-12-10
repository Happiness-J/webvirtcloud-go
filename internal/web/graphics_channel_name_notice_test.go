package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutChannelName(t *testing.T) {
	if graphicsWithoutChannelName(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if graphicsWithoutChannelName(`<domain><devices><graphics type="spice" defaultMode="any"></graphics></devices></domain>`) {
		t.Fatal("graphics without a channel element was marked")
	}
	if !graphicsWithoutChannelName(`<domain><devices><graphics type="spice"><channel></channel></graphics></devices></domain>`) {
		t.Fatal("channel without a name was not marked")
	}
	if !graphicsWithoutChannelName(`<domain><devices><graphics type="spice"><channel name=""></channel></graphics></devices></domain>`) {
		t.Fatal("blank channel name was not marked")
	}
	if !graphicsWithoutChannelName(`<domain><devices><graphics type="spice"><channel name="  "></channel></graphics></devices></domain>`) {
		t.Fatal("padded blank channel name was not marked")
	}
	for _, value := range []string{"audio", "webdav", "maybe", "default"} {
		if !graphicsWithoutChannelName(`<domain><devices><graphics type="spice" defaultMode="secure"><channel name="` + value + `" mode="secure"></channel></graphics></devices></domain>`) {
			t.Fatalf("channel name %q was not marked", value)
		}
	}
	for _, value := range []string{"main", "display", "inputs", "cursor", "playback", "record", "smartcard", "usbredir", " Main ", "DISPLAY", "UsbRedir"} {
		if graphicsWithoutChannelName(`<domain><devices><graphics type="spice"><channel name="` + value + `"></channel></graphics></devices></domain>`) {
			t.Fatalf("known channel name %q was marked", value)
		}
	}
	if !graphicsWithoutChannelName(`<domain><devices><graphics type="vnc"><channel name="main"></channel></graphics><graphics type="spice"><channel name="audio"></channel></graphics></devices></domain>`) {
		t.Fatal("a second console with an unknown channel name was not marked")
	}
	if graphicsWithoutChannelName("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if graphicsWithoutChannelName("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingGraphicsChannelName(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsChannelName": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicschannelname", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台通道名称", "channel", "main", "display", "inputs", "cursor", "playback", "record", "smartcard", "usbredir", "不改控制台", "data-tip", "没有写明图形控制台默认通道"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicschannelname", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "通道名称已写成 main、display、inputs、cursor、playback、record、smartcard 或 usbredir") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
	if strings.Contains(rendered.String(), "这时控制台仍没有可用通道名称") {
		t.Fatal("empty data rendered the missing notice")
	}
}
