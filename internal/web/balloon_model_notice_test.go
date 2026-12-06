package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestBalloonsWithoutModel(t *testing.T) {
	if balloonsWithoutModel(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a balloon was marked")
	}
	if !balloonsWithoutModel(`<domain><devices><memballoon></memballoon></devices></domain>`) {
		t.Fatal("balloon without a model was not marked")
	}
	if !balloonsWithoutModel(`<domain><devices><memballoon model="other"></memballoon></devices></domain>`) {
		t.Fatal("unknown model was not marked")
	}
	for _, model := range []string{"virtio", "virtio-transitional", "virtio-non-transitional", "xen", "none"} {
		if balloonsWithoutModel(`<domain><devices><memballoon model="` + model + `"></memballoon></devices></domain>`) {
			t.Fatalf("%s was marked", model)
		}
	}
	if balloonsWithoutModel("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if balloonsWithoutModel("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingBalloonModel(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingBalloonModel": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingballoonmodel", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存气球型号", "model", "virtio", "不改气球", "data-tip", "内存气球没有开启"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingballoonmodel", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有内存气球") {
		t.Fatal("empty data rendered the missing notice")
	}
}
