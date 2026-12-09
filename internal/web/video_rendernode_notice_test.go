package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVideosWithoutRenderNode(t *testing.T) {
	if videosWithoutRenderNode(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without video was marked")
	}
	if videosWithoutRenderNode(`<domain><devices><video></video></devices></domain>`) {
		t.Fatal("video without a model was marked")
	}
	if videosWithoutRenderNode(`<domain><devices><video><model type="virtio"></model></video></devices></domain>`) {
		t.Fatal("omitted rendernode was marked")
	}
	if !videosWithoutRenderNode(`<domain><devices><video><model type="qxl" rendernode=""></model></video></devices></domain>`) {
		t.Fatal("blank rendernode was not marked")
	}
	if !videosWithoutRenderNode(`<domain><devices><video><model type="vga" rendernode="  "></model></video></devices></domain>`) {
		t.Fatal("padded blank rendernode was not marked")
	}
	for _, value := range []string{"renderD128", "dev/dri/renderD128", "none"} {
		if !videosWithoutRenderNode(`<domain><devices><video><model type="virtio" rendernode="` + value + `"></model></video></devices></domain>`) {
			t.Fatalf("rendernode %q was not marked", value)
		}
	}
	for _, value := range []string{"/dev/dri/renderD128", " /dev/dri/renderD129 "} {
		if videosWithoutRenderNode(`<domain><devices><video><model type="virtio" rendernode="` + value + `"></model></video></devices></domain>`) {
			t.Fatalf("device path %q was marked", value)
		}
	}
	if !videosWithoutRenderNode(`<domain><devices><video><model type="virtio" rendernode="/dev/dri/renderD128"></model></video><video><model type="qxl" rendernode="card0"></model></video></devices></domain>`) {
		t.Fatal("a second adapter with an invalid rendernode was not marked")
	}
	if videosWithoutRenderNode("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if videosWithoutRenderNode("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingVideoRenderNode(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingVideoRenderNode": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvideorendernode", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明显卡渲染节点", "rendernode", "/dev/", "不改显卡", "data-tip", "显卡没有写明渲染节点"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvideorendernode", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "渲染节点已以 /dev/ 开头") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
