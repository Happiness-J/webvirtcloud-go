package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVideosWithoutModel(t *testing.T) {
	if videosWithoutModel(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without video was marked")
	}
	if !videosWithoutModel(`<domain><devices><video><model vram="16384" heads="1"></model></video></devices></domain>`) {
		t.Fatal("video without a model type was not marked")
	}
	if !videosWithoutModel(`<domain><devices><video><model type="other"></model></video></devices></domain>`) {
		t.Fatal("unknown model was not marked")
	}
	for _, model := range []string{"virtio", "qxl", "vga", "bochs", "none"} {
		if videosWithoutModel(`<domain><devices><video><model type="` + model + `" vram="16384"></model></video></devices></domain>`) {
			t.Fatalf("%s was marked", model)
		}
	}
	if videosWithoutModel("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if videosWithoutModel("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingVideoModel(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingVideoModel": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvideomodel", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明显卡型号", "model", "virtio", "不改显卡", "data-tip", "显卡仍是模拟型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvideomodel", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有显卡") {
		t.Fatal("empty data rendered the missing notice")
	}
}
