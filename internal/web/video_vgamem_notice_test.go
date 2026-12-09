package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVideosWithoutVGAMem(t *testing.T) {
	if videosWithoutVGAMem(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without video was marked")
	}
	if videosWithoutVGAMem(`<domain><devices><video></video></devices></domain>`) {
		t.Fatal("video without a model was marked")
	}
	if videosWithoutVGAMem(`<domain><devices><video><model type="virtio"></model></video></devices></domain>`) {
		t.Fatal("omitted vgamem was marked")
	}
	if !videosWithoutVGAMem(`<domain><devices><video><model type="qxl" vgamem=""></model></video></devices></domain>`) {
		t.Fatal("blank vgamem was not marked")
	}
	if !videosWithoutVGAMem(`<domain><devices><video><model type="vga" vgamem="  "></model></video></devices></domain>`) {
		t.Fatal("padded blank vgamem was not marked")
	}
	for _, value := range []string{"0", "-1", "1.5", "two"} {
		if !videosWithoutVGAMem(`<domain><devices><video><model type="bochs" vgamem="` + value + `"></model></video></devices></domain>`) {
			t.Fatalf("vgamem %q was not marked", value)
		}
	}
	for _, value := range []string{"1", "16", " 16384 "} {
		if videosWithoutVGAMem(`<domain><devices><video><model type="virtio" vgamem="` + value + `"></model></video></devices></domain>`) {
			t.Fatalf("positive vgamem %q was marked", value)
		}
	}
	if !videosWithoutVGAMem(`<domain><devices><video><model type="virtio" vgamem="16"></model></video><video><model type="qxl" vgamem="0"></model></video></devices></domain>`) {
		t.Fatal("a second adapter with an invalid vgamem was not marked")
	}
	if videosWithoutVGAMem("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if videosWithoutVGAMem("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingVideoVGAMem(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingVideoVGAMem": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvideovgamem", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明显卡 64K 显存块", "vgamem", "正整数", "不改显卡", "data-tip", "显卡没有写明显存 64K 块"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvideovgamem", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "64K 显存块已是正整数") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
