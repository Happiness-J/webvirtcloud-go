package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVideosWithoutPrimary(t *testing.T) {
	if videosWithoutPrimary(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without video was marked")
	}
	if videosWithoutPrimary(`<domain><devices><video></video></devices></domain>`) {
		t.Fatal("video without a model was marked")
	}
	if videosWithoutPrimary(`<domain><devices><video><model type="virtio"></model></video></devices></domain>`) {
		t.Fatal("omitted primary was marked")
	}
	if !videosWithoutPrimary(`<domain><devices><video><model type="qxl" primary=""></model></video></devices></domain>`) {
		t.Fatal("blank primary was not marked")
	}
	if !videosWithoutPrimary(`<domain><devices><video><model type="vga" primary="  "></model></video></devices></domain>`) {
		t.Fatal("padded blank primary was not marked")
	}
	if !videosWithoutPrimary(`<domain><devices><video><model type="bochs" primary="maybe"></model></video></devices></domain>`) {
		t.Fatal("unknown primary was not marked")
	}
	for _, value := range []string{"yes", "no", " YES ", "No"} {
		if videosWithoutPrimary(`<domain><devices><video><model type="virtio" primary="` + value + `"></model></video></devices></domain>`) {
			t.Fatalf("primary %q was marked", value)
		}
	}
	if !videosWithoutPrimary(`<domain><devices><video><model type="virtio" primary="yes"></model></video><video><model type="qxl" primary="other"></model></video></devices></domain>`) {
		t.Fatal("a second adapter with an invalid primary was not marked")
	}
	if videosWithoutPrimary("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if videosWithoutPrimary("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingVideoPrimary(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingVideoPrimary": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvideoprimary", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明显卡主显卡", "primary", "yes", "no", "不改显卡", "data-tip", "没有写明显卡型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvideoprimary", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "主显卡已写成 yes 或 no") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
