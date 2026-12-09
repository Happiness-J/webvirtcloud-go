package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVideosWithoutVRAM64(t *testing.T) {
	if videosWithoutVRAM64(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without video was marked")
	}
	if videosWithoutVRAM64(`<domain><devices><video></video></devices></domain>`) {
		t.Fatal("video without a model was marked")
	}
	if videosWithoutVRAM64(`<domain><devices><video><model type="virtio"></model></video></devices></domain>`) {
		t.Fatal("omitted vram64 was marked")
	}
	if !videosWithoutVRAM64(`<domain><devices><video><model type="qxl" vram64=""></model></video></devices></domain>`) {
		t.Fatal("blank vram64 was not marked")
	}
	if !videosWithoutVRAM64(`<domain><devices><video><model type="vga" vram64="  "></model></video></devices></domain>`) {
		t.Fatal("padded blank vram64 was not marked")
	}
	for _, value := range []string{"0", "-1", "1.5", "two"} {
		if !videosWithoutVRAM64(`<domain><devices><video><model type="bochs" vram64="` + value + `"></model></video></devices></domain>`) {
			t.Fatalf("vram64 %q was not marked", value)
		}
	}
	for _, value := range []string{"1", "65536", " 8192 "} {
		if videosWithoutVRAM64(`<domain><devices><video><model type="virtio" vram64="` + value + `"></model></video></devices></domain>`) {
			t.Fatalf("positive vram64 %q was marked", value)
		}
	}
	if !videosWithoutVRAM64(`<domain><devices><video><model type="virtio" vram64="65536"></model></video><video><model type="qxl" vram64="0"></model></video></devices></domain>`) {
		t.Fatal("a second adapter with an invalid vram64 was not marked")
	}
	if videosWithoutVRAM64("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if videosWithoutVRAM64("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingVideoVRAM64(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingVideoVRAM64": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvideovram64", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明显卡 64 位显存", "vram64", "正整数", "不改显卡", "data-tip", "显卡没有写明 64 位显存"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvideovram64", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "64 位显存已是正整数") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
