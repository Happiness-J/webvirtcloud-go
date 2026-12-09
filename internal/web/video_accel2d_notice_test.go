package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVideosWithoutAccel2D(t *testing.T) {
	if videosWithoutAccel2D(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without video was marked")
	}
	if videosWithoutAccel2D(`<domain><devices><video></video></devices></domain>`) {
		t.Fatal("video without a model was marked")
	}
	if videosWithoutAccel2D(`<domain><devices><video><model type="virtio"></model></video></devices></domain>`) {
		t.Fatal("omitted accel2d was marked")
	}
	if !videosWithoutAccel2D(`<domain><devices><video><model type="qxl" accel2d=""></model></video></devices></domain>`) {
		t.Fatal("blank accel2d was not marked")
	}
	if !videosWithoutAccel2D(`<domain><devices><video><model type="vga" accel2d="  "></model></video></devices></domain>`) {
		t.Fatal("padded blank accel2d was not marked")
	}
	if !videosWithoutAccel2D(`<domain><devices><video><model type="bochs" accel2d="maybe"></model></video></devices></domain>`) {
		t.Fatal("unknown accel2d was not marked")
	}
	for _, value := range []string{"yes", "no", " YES ", "No"} {
		if videosWithoutAccel2D(`<domain><devices><video><model type="virtio" accel2d="` + value + `"></model></video></devices></domain>`) {
			t.Fatalf("accel2d %q was marked", value)
		}
	}
	if !videosWithoutAccel2D(`<domain><devices><video><model type="virtio" accel2d="yes"></model></video><video><model type="qxl" accel2d="other"></model></video></devices></domain>`) {
		t.Fatal("a second adapter with an invalid accel2d was not marked")
	}
	if videosWithoutAccel2D("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if videosWithoutAccel2D("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingVideoAccel2D(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingVideoAccel2D": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvideoaccel2d", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明显卡二维加速", "accel2d", "yes", "no", "不改显卡", "data-tip", "显卡没有打开二维加速"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvideoaccel2d", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "二维加速已写成 yes 或 no") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
