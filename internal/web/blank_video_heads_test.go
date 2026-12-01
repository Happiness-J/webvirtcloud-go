package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestBlankVideoHeads(t *testing.T) {
	if !blankVideoHeads(`<domain><devices><video><model type="virtio"/></video></devices></domain>`) {
		t.Fatal("virtio without heads was not marked")
	}
	if !blankVideoHeads(`<domain><devices><video><model type="qxl" vram="65536"/></video></devices></domain>`) {
		t.Fatal("model with vram but no heads was not marked")
	}
	if !blankVideoHeads(`<domain><devices><video><model type="vga" heads=""/></video></devices></domain>`) {
		t.Fatal("empty heads was not marked")
	}
	if !blankVideoHeads(`<domain><devices><video><model type="vga" heads="  "/></video></devices></domain>`) {
		t.Fatal("padded empty heads was not marked")
	}
	if !blankVideoHeads(`<domain><devices><video><model type="vga" heads="0"/></video></devices></domain>`) {
		t.Fatal("zero heads was not marked")
	}
	if !blankVideoHeads(`<domain><devices><video><model type="vga" heads="default"/></video></devices></domain>`) {
		t.Fatal("non-numeric heads was not marked")
	}
	if blankVideoHeads(`<domain><devices><video><model type="virtio" heads="1"/></video></devices></domain>`) {
		t.Fatal("stated heads was marked")
	}
	if blankVideoHeads(`<domain><devices><video><model type="qxl" heads=" 2 " vram="65536"/></video></devices></domain>`) {
		t.Fatal("padded positive heads was marked")
	}
	if blankVideoHeads(`<domain><devices></devices></domain>`) {
		t.Fatal("missing video was marked")
	}
	if blankVideoHeads(`<domain><devices><video><model/></video></devices></domain>`) {
		t.Fatal("video without a model was marked")
	}
	if blankVideoHeads("<not") {
		t.Fatal("invalid XML was marked")
	}
	if blankVideoHeads("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersBlankVideoHeads(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"BlankVideoHeads": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankvideoheads", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"显卡没有写明显示头", "heads", "默认", "不改显示头", "不改型号", "data-tip", "显存", "模拟型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankvideoheads", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "显示头已填写") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
