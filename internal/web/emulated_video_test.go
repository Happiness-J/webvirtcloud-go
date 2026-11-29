package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestEmulatedVideoModelSkipsVirtio(t *testing.T) {
	xmlText := `<domain><devices>
		<video><model type="vga" vram="65536"/></video>
		<video><model type="virtio" vram="131072"/></video>
	</devices></domain>`
	got := emulatedVideoModel(xmlText)
	if got == nil || got.Model != "vga" || got.VRAM != 64 {
		t.Fatalf("emulated video = %#v", got)
	}
	if emulatedVideoModel(`<domain><devices><video><model type="virtio" vram="16384"/></video></devices></domain>`) != nil {
		t.Fatal("virtio video was marked")
	}
	if emulatedVideoModel(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("missing video was marked")
	}
	if emulatedVideoModel("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
}

func TestVMDetailRendersEmulatedVideo(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"EmulatedVideo": &emulatedVideo{Model: "qxl", VRAM: 64},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "emulatedvideo", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"模拟显卡", "qxl", "64 MiB", "不改显卡"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "emulatedvideo", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "当前显卡是 virtio") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
