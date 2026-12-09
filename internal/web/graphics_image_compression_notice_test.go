package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutImageCompression(t *testing.T) {
	if graphicsWithoutImageCompression(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if graphicsWithoutImageCompression(`<domain><devices><graphics type="spice" compression="maybe"></graphics></devices></domain>`) {
		t.Fatal("graphics without an image element was marked")
	}
	if graphicsWithoutImageCompression(`<domain><devices><graphics type="spice"><streaming mode="filter"></streaming></graphics></devices></domain>`) {
		t.Fatal("graphics without an image element was marked")
	}
	if !graphicsWithoutImageCompression(`<domain><devices><graphics type="spice"><image></image></graphics></devices></domain>`) {
		t.Fatal("image without compression was not marked")
	}
	if !graphicsWithoutImageCompression(`<domain><devices><graphics type="spice"><image compression=""></image></graphics></devices></domain>`) {
		t.Fatal("blank image compression was not marked")
	}
	if !graphicsWithoutImageCompression(`<domain><devices><graphics type="spice"><image compression="  "></image></graphics></devices></domain>`) {
		t.Fatal("padded blank image compression was not marked")
	}
	for _, value := range []string{"auto", "lz4", "maybe", "never"} {
		if !graphicsWithoutImageCompression(`<domain><devices><graphics type="spice" compression="auto"><image compression="` + value + `"></image></graphics></devices></domain>`) {
			t.Fatalf("image compression %q was not marked", value)
		}
	}
	for _, value := range []string{"auto_glz", "auto_lz", "quic", "glz", "lz", "off", " Auto_GLZ ", "QUIC", "Lz"} {
		if graphicsWithoutImageCompression(`<domain><devices><graphics type="spice"><image compression="` + value + `"></image></graphics></devices></domain>`) {
			t.Fatalf("known image compression %q was marked", value)
		}
	}
	if !graphicsWithoutImageCompression(`<domain><devices><graphics type="vnc"><image compression="glz"></image></graphics><graphics type="spice"><image compression="maybe"></image></graphics></devices></domain>`) {
		t.Fatal("a second console with an invalid image compression was not marked")
	}
	if graphicsWithoutImageCompression("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if graphicsWithoutImageCompression("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingGraphicsImageCompression(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsImageCompression": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsimagecompression", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台图像压缩", "image", "auto_glz", "auto_lz", "quic", "glz", "lz", "off", "不改控制台", "data-tip", "没有写明图形控制台压缩"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsimagecompression", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "图像压缩已写成 auto_glz、auto_lz、quic、glz、lz 或 off") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
