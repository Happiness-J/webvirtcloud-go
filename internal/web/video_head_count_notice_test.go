package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVideosWithoutHeadCount(t *testing.T) {
	if videosWithoutHeadCount(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without video was marked")
	}
	if videosWithoutHeadCount(`<domain><devices><video></video></devices></domain>`) {
		t.Fatal("video without a model was marked")
	}
	if videosWithoutHeadCount(`<domain><devices><video><model type="virtio"></model></video></devices></domain>`) {
		t.Fatal("omitted heads was marked")
	}
	if !videosWithoutHeadCount(`<domain><devices><video><model type="qxl" heads=""></model></video></devices></domain>`) {
		t.Fatal("blank heads was not marked")
	}
	if !videosWithoutHeadCount(`<domain><devices><video><model type="vga" heads="  "></model></video></devices></domain>`) {
		t.Fatal("padded blank heads was not marked")
	}
	for _, value := range []string{"0", "-1", "1.5", "two"} {
		if !videosWithoutHeadCount(`<domain><devices><video><model type="bochs" heads="` + value + `"></model></video></devices></domain>`) {
			t.Fatalf("heads %q was not marked", value)
		}
	}
	for _, value := range []string{"1", "2", " 4 "} {
		if videosWithoutHeadCount(`<domain><devices><video><model type="virtio" heads="` + value + `"></model></video></devices></domain>`) {
			t.Fatalf("positive heads %q was marked", value)
		}
	}
	if !videosWithoutHeadCount(`<domain><devices><video><model type="virtio" heads="1"></model></video><video><model type="qxl" heads="0"></model></video></devices></domain>`) {
		t.Fatal("a second adapter with an invalid head count was not marked")
	}
	if videosWithoutHeadCount("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if videosWithoutHeadCount("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingVideoHeadCount(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingVideoHeadCount": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvideoheadcount", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明显卡显示头数量", "heads", "正整数", "不改显卡", "data-tip", "显卡没有写明显示头"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvideoheadcount", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "显示头数量已是正整数") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
