package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutStreamingMode(t *testing.T) {
	if graphicsWithoutStreamingMode(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if graphicsWithoutStreamingMode(`<domain><devices><graphics type="spice"><image compression="maybe"></image></graphics></devices></domain>`) {
		t.Fatal("graphics without a streaming element was marked")
	}
	if graphicsWithoutStreamingMode(`<domain><devices><graphics type="spice" compression="auto"></graphics></devices></domain>`) {
		t.Fatal("graphics without a streaming element was marked")
	}
	if !graphicsWithoutStreamingMode(`<domain><devices><graphics type="spice"><streaming></streaming></graphics></devices></domain>`) {
		t.Fatal("streaming without mode was not marked")
	}
	if !graphicsWithoutStreamingMode(`<domain><devices><graphics type="spice"><streaming mode=""></streaming></graphics></devices></domain>`) {
		t.Fatal("blank streaming mode was not marked")
	}
	if !graphicsWithoutStreamingMode(`<domain><devices><graphics type="spice"><streaming mode="  "></streaming></graphics></devices></domain>`) {
		t.Fatal("padded blank streaming mode was not marked")
	}
	for _, value := range []string{"auto", "filter-all", "maybe", "never", "on"} {
		if !graphicsWithoutStreamingMode(`<domain><devices><graphics type="spice"><image compression="glz"></image><streaming mode="` + value + `"></streaming></graphics></devices></domain>`) {
			t.Fatalf("streaming mode %q was not marked", value)
		}
	}
	for _, value := range []string{"filter", "all", "off", " Filter ", "ALL", "Off"} {
		if graphicsWithoutStreamingMode(`<domain><devices><graphics type="spice"><streaming mode="` + value + `"></streaming></graphics></devices></domain>`) {
			t.Fatalf("known streaming mode %q was marked", value)
		}
	}
	if !graphicsWithoutStreamingMode(`<domain><devices><graphics type="vnc"><streaming mode="filter"></streaming></graphics><graphics type="spice"><streaming mode="maybe"></streaming></graphics></devices></domain>`) {
		t.Fatal("a second console with an invalid streaming mode was not marked")
	}
	if graphicsWithoutStreamingMode("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if graphicsWithoutStreamingMode("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingGraphicsStreamingMode(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsStreamingMode": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsstreaming", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台视频流", "streaming", "filter", "all", "off", "不改控制台", "data-tip", "没有写明图形控制台图像压缩"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsstreaming", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "视频流模式已写成 filter、all 或 off") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
