package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVideosWithoutVRAM(t *testing.T) {
	if videosWithoutVRAM(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without video was marked")
	}
	if videosWithoutVRAM(`<domain><devices><video></video></devices></domain>`) {
		t.Fatal("video without a model was marked")
	}
	if videosWithoutVRAM(`<domain><devices><video><model type="virtio"></model></video></devices></domain>`) {
		t.Fatal("omitted vram was marked")
	}
	if !videosWithoutVRAM(`<domain><devices><video><model type="qxl" vram=""></model></video></devices></domain>`) {
		t.Fatal("blank vram was not marked")
	}
	if !videosWithoutVRAM(`<domain><devices><video><model type="vga" vram="  "></model></video></devices></domain>`) {
		t.Fatal("padded blank vram was not marked")
	}
	for _, value := range []string{"0", "-1", "1.5", "two"} {
		if !videosWithoutVRAM(`<domain><devices><video><model type="bochs" vram="` + value + `"></model></video></devices></domain>`) {
			t.Fatalf("vram %q was not marked", value)
		}
	}
	for _, value := range []string{"1", "16384", " 65536 "} {
		if videosWithoutVRAM(`<domain><devices><video><model type="virtio" vram="` + value + `"></model></video></devices></domain>`) {
			t.Fatalf("positive vram %q was marked", value)
		}
	}
	if !videosWithoutVRAM(`<domain><devices><video><model type="virtio" vram="16384"></model></video><video><model type="qxl" vram="0"></model></video></devices></domain>`) {
		t.Fatal("a second adapter with an invalid vram was not marked")
	}
	if videosWithoutVRAM("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if videosWithoutVRAM("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingVideoVRAM(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingVideoVRAM": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvideovram", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明显卡显存", "vram", "正整数", "不改显卡", "data-tip", "显卡没有写明显存"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvideovram", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "显存已是正整数") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
