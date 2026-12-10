package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutChannelMode(t *testing.T) {
	if graphicsWithoutChannelMode(`<domain><devices></devices></domain>`) {
		t.Fatal("a guest without graphics was marked")
	}
	if graphicsWithoutChannelMode(`<domain><devices><graphics type="spice" defaultMode="any"></graphics></devices></domain>`) {
		t.Fatal("a graphics console without a channel element was marked")
	}
	if !graphicsWithoutChannelMode(`<domain><devices><graphics type="spice"><channel></channel></graphics></devices></domain>`) {
		t.Fatal("a channel without mode was not marked")
	}
	if !graphicsWithoutChannelMode(`<domain><devices><graphics type="spice"><channel mode=""></channel></graphics></devices></domain>`) {
		t.Fatal("blank channel mode was not marked")
	}
	if !graphicsWithoutChannelMode(`<domain><devices><graphics type="spice"><channel mode="  "></channel></graphics></devices></domain>`) {
		t.Fatal("padded blank channel mode was not marked")
	}
	for _, value := range []string{"any", "yes", "no", "auto", "main"} {
		if !graphicsWithoutChannelMode(`<domain><devices><graphics type="spice" defaultMode="secure"><channel name="main" mode="` + value + `"></channel></graphics></devices></domain>`) {
			t.Fatalf("channel mode %q was not marked", value)
		}
	}
	for _, value := range []string{"secure", "insecure", "Secure", " INSECURE "} {
		if graphicsWithoutChannelMode(`<domain><devices><graphics type="spice"><channel mode="` + value + `"></channel></graphics></devices></domain>`) {
			t.Fatalf("known channel mode %q was marked", value)
		}
	}
	if !graphicsWithoutChannelMode(`<domain><devices><graphics type="vnc"><channel mode="secure"></channel></graphics><graphics type="spice"><channel mode="maybe"></channel></graphics></devices></domain>`) {
		t.Fatal("a second console with an unknown channel mode was not marked")
	}
	if graphicsWithoutChannelMode("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if graphicsWithoutChannelMode("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingGraphicsChannelMode(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsChannelMode": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicschannelmode", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台通道模式", "channel", "mode", "secure", "insecure", "不改控制台", "data-tip", "没有写明图形控制台默认通道"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicschannelmode", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "通道模式已写成 secure 或 insecure") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
	if strings.Contains(rendered.String(), "这时控制台仍没有可用通道安全模式") {
		t.Fatal("empty data rendered the missing notice")
	}
}
