package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVideosWithoutVGAConf(t *testing.T) {
	if videosWithoutVGAConf(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without video was marked")
	}
	if videosWithoutVGAConf(`<domain><devices><video></video></devices></domain>`) {
		t.Fatal("video without a model was marked")
	}
	if videosWithoutVGAConf(`<domain><devices><video><model type="virtio"></model></video></devices></domain>`) {
		t.Fatal("omitted vgaconf was marked")
	}
	if !videosWithoutVGAConf(`<domain><devices><video><model type="qxl" vgaconf=""></model></video></devices></domain>`) {
		t.Fatal("blank vgaconf was not marked")
	}
	if !videosWithoutVGAConf(`<domain><devices><video><model type="vga" vgaconf="  "></model></video></devices></domain>`) {
		t.Fatal("padded blank vgaconf was not marked")
	}
	if !videosWithoutVGAConf(`<domain><devices><video><model type="bochs" vgaconf="maybe"></model></video></devices></domain>`) {
		t.Fatal("unknown vgaconf was not marked")
	}
	for _, value := range []string{"io", "on", "off", " IO ", "On"} {
		if videosWithoutVGAConf(`<domain><devices><video><model type="virtio" vgaconf="` + value + `"></model></video></devices></domain>`) {
			t.Fatalf("vgaconf %q was marked", value)
		}
	}
	if !videosWithoutVGAConf(`<domain><devices><video><model type="virtio" vgaconf="io"></model></video><video><model type="qxl" vgaconf="other"></model></video></devices></domain>`) {
		t.Fatal("a second adapter with an invalid text mode was not marked")
	}
	if videosWithoutVGAConf("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if videosWithoutVGAConf("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingVideoVGAConf(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingVideoVGAConf": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvideovgaconf", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明显卡文本模式", "vgaconf", "io", "on", "off", "不改显卡", "data-tip", "显卡没有写明文本模式"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvideovgaconf", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "文本模式已是 io、on 或 off") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
