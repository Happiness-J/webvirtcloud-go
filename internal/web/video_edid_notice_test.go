package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVideosWithoutEDID(t *testing.T) {
	if videosWithoutEDID(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without video was marked")
	}
	if videosWithoutEDID(`<domain><devices><video></video></devices></domain>`) {
		t.Fatal("video without a model was marked")
	}
	if videosWithoutEDID(`<domain><devices><video><model type="virtio"></model></video></devices></domain>`) {
		t.Fatal("omitted edid was marked")
	}
	if !videosWithoutEDID(`<domain><devices><video><model type="qxl" edid=""></model></video></devices></domain>`) {
		t.Fatal("blank edid was not marked")
	}
	if !videosWithoutEDID(`<domain><devices><video><model type="vga" edid="  "></model></video></devices></domain>`) {
		t.Fatal("padded blank edid was not marked")
	}
	for _, value := range []string{"on", "off", "maybe"} {
		if !videosWithoutEDID(`<domain><devices><video><model type="bochs" edid="` + value + `"></model></video></devices></domain>`) {
			t.Fatalf("edid %q was not marked", value)
		}
	}
	for _, value := range []string{"yes", "no", " YES ", "No"} {
		if videosWithoutEDID(`<domain><devices><video><model type="virtio" edid="` + value + `"></model></video></devices></domain>`) {
			t.Fatalf("edid %q was marked", value)
		}
	}
	if !videosWithoutEDID(`<domain><devices><video><model type="virtio" edid="yes"></model></video><video><model type="qxl" edid="on"></model></video></devices></domain>`) {
		t.Fatal("a second adapter with an invalid edid was not marked")
	}
	if videosWithoutEDID("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if videosWithoutEDID("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingVideoEDID(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingVideoEDID": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvideoedid", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明显卡显示器标识", "edid", "yes", "no", "不改显卡", "data-tip", "显卡没有打开显示器标识"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvideoedid", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "显示器标识已写成 yes 或 no") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
