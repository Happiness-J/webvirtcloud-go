package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutJPEGCompression(t *testing.T) {
	if graphicsWithoutJPEGCompression(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if graphicsWithoutJPEGCompression(`<domain><devices><graphics type="spice"><image compression="maybe"></image></graphics></devices></domain>`) {
		t.Fatal("graphics without a jpeg element was marked")
	}
	if graphicsWithoutJPEGCompression(`<domain><devices><graphics type="spice" compression="auto"></graphics></devices></domain>`) {
		t.Fatal("graphics without a jpeg element was marked")
	}
	if !graphicsWithoutJPEGCompression(`<domain><devices><graphics type="spice"><jpeg></jpeg></graphics></devices></domain>`) {
		t.Fatal("jpeg without compression was not marked")
	}
	if !graphicsWithoutJPEGCompression(`<domain><devices><graphics type="spice"><jpeg compression=""></jpeg></graphics></devices></domain>`) {
		t.Fatal("blank jpeg compression was not marked")
	}
	if !graphicsWithoutJPEGCompression(`<domain><devices><graphics type="spice"><jpeg compression="  "></jpeg></graphics></devices></domain>`) {
		t.Fatal("padded blank jpeg compression was not marked")
	}
	for _, value := range []string{"maybe", "off", "on", "yes", "no", "auto_glz", "glz", "quic"} {
		if !graphicsWithoutJPEGCompression(`<domain><devices><graphics type="spice"><image compression="glz"></image><jpeg compression="` + value + `"></jpeg></graphics></devices></domain>`) {
			t.Fatalf("jpeg compression %q was not marked", value)
		}
	}
	for _, value := range []string{"auto", "never", "always", " Auto ", "NEVER", "Always"} {
		if graphicsWithoutJPEGCompression(`<domain><devices><graphics type="spice"><jpeg compression="` + value + `"></jpeg></graphics></devices></domain>`) {
			t.Fatalf("known jpeg compression %q was marked", value)
		}
	}
	if !graphicsWithoutJPEGCompression(`<domain><devices><graphics type="vnc"><jpeg compression="auto"></jpeg></graphics><graphics type="spice"><jpeg compression="maybe"></jpeg></graphics></devices></domain>`) {
		t.Fatal("a second console with an invalid jpeg compression was not marked")
	}
	if graphicsWithoutJPEGCompression("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if graphicsWithoutJPEGCompression("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingGraphicsJPEGCompression(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsJPEGCompression": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsjpegcompression", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台 JPEG 压缩", "jpeg", "auto", "never", "always", "不改控制台", "data-tip", "没有写明图形控制台图像压缩"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsjpegcompression", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "JPEG 压缩已写成 auto、never 或 always") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
