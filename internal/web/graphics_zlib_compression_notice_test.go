package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutZlibCompression(t *testing.T) {
	if graphicsWithoutZlibCompression(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if graphicsWithoutZlibCompression(`<domain><devices><graphics type="spice"><jpeg compression="auto"></jpeg></graphics></devices></domain>`) {
		t.Fatal("graphics without a zlib element was marked")
	}
	if graphicsWithoutZlibCompression(`<domain><devices><graphics type="spice" compression="auto"></graphics></devices></domain>`) {
		t.Fatal("graphics without a zlib element was marked")
	}
	if !graphicsWithoutZlibCompression(`<domain><devices><graphics type="spice"><zlib></zlib></graphics></devices></domain>`) {
		t.Fatal("zlib without compression was not marked")
	}
	if !graphicsWithoutZlibCompression(`<domain><devices><graphics type="spice"><zlib compression=""></zlib></graphics></devices></domain>`) {
		t.Fatal("blank zlib compression was not marked")
	}
	if !graphicsWithoutZlibCompression(`<domain><devices><graphics type="spice"><zlib compression="  "></zlib></graphics></devices></domain>`) {
		t.Fatal("padded blank zlib compression was not marked")
	}
	for _, value := range []string{"maybe", "off", "on", "yes", "no", "auto_glz", "glz", "quic"} {
		if !graphicsWithoutZlibCompression(`<domain><devices><graphics type="spice"><jpeg compression="always"></jpeg><zlib compression="` + value + `"></zlib></graphics></devices></domain>`) {
			t.Fatalf("zlib compression %q was not marked", value)
		}
	}
	for _, value := range []string{"auto", "never", "always", " Auto ", "NEVER", "Always"} {
		if graphicsWithoutZlibCompression(`<domain><devices><graphics type="spice"><zlib compression="` + value + `"></zlib></graphics></devices></domain>`) {
			t.Fatalf("known zlib compression %q was marked", value)
		}
	}
	if !graphicsWithoutZlibCompression(`<domain><devices><graphics type="vnc"><zlib compression="auto"></zlib></graphics><graphics type="spice"><zlib compression="maybe"></zlib></graphics></devices></domain>`) {
		t.Fatal("a second console with an invalid zlib compression was not marked")
	}
	if graphicsWithoutZlibCompression("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if graphicsWithoutZlibCompression("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingGraphicsZlibCompression(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsZlibCompression": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicszlibcompression", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台无损压缩", "zlib", "auto", "never", "always", "不改控制台", "data-tip", "没有写明图形控制台 JPEG 压缩"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicszlibcompression", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "无损压缩已写成 auto、never 或 always") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
