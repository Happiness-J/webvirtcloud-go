package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVideosWithoutBlob(t *testing.T) {
	if videosWithoutBlob(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without video was marked")
	}
	if videosWithoutBlob(`<domain><devices><video><model type="virtio"></model></video></devices></domain>`) {
		t.Fatal("omitted blob was marked")
	}
	if videosWithoutBlob(`<domain><devices><video><model type="qxl" blob="maybe"></model></video></devices></domain>`) {
		t.Fatal("non-virtio blob was marked")
	}
	if !videosWithoutBlob(`<domain><devices><video><model type="virtio" blob=""></model></video></devices></domain>`) {
		t.Fatal("blank blob was not marked")
	}
	if !videosWithoutBlob(`<domain><devices><video><model type="Virtio" blob="  "></model></video></devices></domain>`) {
		t.Fatal("padded blank blob was not marked")
	}
	if !videosWithoutBlob(`<domain><devices><video><model type="virtio" blob="yes"></model></video></devices></domain>`) {
		t.Fatal("unknown blob was not marked")
	}
	for _, value := range []string{"on", "off", " ON ", "Off"} {
		if videosWithoutBlob(`<domain><devices><video><model type="virtio" blob="` + value + `"></model></video></devices></domain>`) {
			t.Fatalf("blob %q was marked", value)
		}
	}
	if !videosWithoutBlob(`<domain><devices><video><model type="virtio" blob="on"></model></video><video><model type="virtio" blob="maybe"></model></video></devices></domain>`) {
		t.Fatal("a second virtio adapter with an invalid blob was not marked")
	}
	if videosWithoutBlob("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if videosWithoutBlob("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingVideoBlob(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingVideoBlob": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvideoblob", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明显卡显示缓冲", "blob", "on", "off", "不改显卡", "data-tip", "显卡没有打开显示缓冲"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvideoblob", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "显示缓冲已写成 on 或 off") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
