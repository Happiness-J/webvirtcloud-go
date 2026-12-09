package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVideosWithoutResolution(t *testing.T) {
	if videosWithoutResolution(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without video was marked")
	}
	if videosWithoutResolution(`<domain><devices><video></video></devices></domain>`) {
		t.Fatal("video without a model was marked")
	}
	if videosWithoutResolution(`<domain><devices><video><model type="virtio"></model></video></devices></domain>`) {
		t.Fatal("omitted resolution was marked")
	}
	if videosWithoutResolution(`<domain><devices><video><model type="qxl"><resolution x="1280" y="720"></resolution></model></video></devices></domain>`) {
		t.Fatal("positive resolution was marked")
	}
	if !videosWithoutResolution(`<domain><devices><video><model type="vga"><resolution x="" y="720"></resolution></model></video></devices></domain>`) {
		t.Fatal("blank x was not marked")
	}
	if !videosWithoutResolution(`<domain><devices><video><model type="vga"><resolution x="  " y="720"></resolution></model></video></devices></domain>`) {
		t.Fatal("padded blank x was not marked")
	}
	if !videosWithoutResolution(`<domain><devices><video><model type="vga"><resolution x="1280" y=""></resolution></model></video></devices></domain>`) {
		t.Fatal("blank y was not marked")
	}
	if !videosWithoutResolution(`<domain><devices><video><model type="vga"><resolution></resolution></model></video></devices></domain>`) {
		t.Fatal("missing x and y were not marked")
	}
	for _, pair := range [][2]string{{"0", "720"}, {"1280", "0"}, {"-1", "720"}, {"1280", "-1"}, {"1.5", "720"}, {"wide", "720"}, {"1280", "tall"}} {
		if !videosWithoutResolution(`<domain><devices><video><model type="bochs"><resolution x="` + pair[0] + `" y="` + pair[1] + `"></resolution></model></video></devices></domain>`) {
			t.Fatalf("resolution %q x %q was not marked", pair[0], pair[1])
		}
	}
	for _, pair := range [][2]string{{"1", "1"}, {"1920", "1080"}, {" 800 ", " 600 "}} {
		if videosWithoutResolution(`<domain><devices><video><model type="virtio"><resolution x="` + pair[0] + `" y="` + pair[1] + `"></resolution></model></video></devices></domain>`) {
			t.Fatalf("positive resolution %q x %q was marked", pair[0], pair[1])
		}
	}
	if videosWithoutResolution(`<domain><devices><video><model type="cirrus"></model></video></devices></domain>`) {
		t.Fatal("an invalid video model without resolution was marked")
	}
	if !videosWithoutResolution(`<domain><devices><video><model type="virtio"><resolution x="1280" y="720"></resolution></model></video><video><model type="qxl"><resolution x="0" y="720"></resolution></model></video></devices></domain>`) {
		t.Fatal("a second adapter with an invalid resolution was not marked")
	}
	if videosWithoutResolution("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if videosWithoutResolution("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingVideoResolution(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingVideoResolution": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvideoresolution", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明显卡分辨率", "resolution", "正整数", "不改显卡", "data-tip", "没有写明显卡型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvideoresolution", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "分辨率的宽和高都已是正整数") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
