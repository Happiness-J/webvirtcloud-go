package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestBlankVideoPrimary(t *testing.T) {
	if !blankVideoPrimary(`<domain><devices><video><model type="virtio"/></video></devices></domain>`) {
		t.Fatal("virtio without primary was not marked")
	}
	if !blankVideoPrimary(`<domain><devices><video><model type="qxl" vram="65536" heads="1" vgamem="16" vgaconf="io"/></video></devices></domain>`) {
		t.Fatal("model with vram, heads, vgamem, and vgaconf but no primary was not marked")
	}
	if !blankVideoPrimary(`<domain><devices><video><model type="vga" primary=""/></video></devices></domain>`) {
		t.Fatal("empty primary was not marked")
	}
	if !blankVideoPrimary(`<domain><devices><video><model type="vga" primary="  "/></video></devices></domain>`) {
		t.Fatal("padded empty primary was not marked")
	}
	if !blankVideoPrimary(`<domain><devices><video><model type="virtio" primary="no"/></video></devices></domain>`) {
		t.Fatal("primary no was not marked")
	}
	if blankVideoPrimary(`<domain><devices><video><model type="qxl" primary=" YES "/></video></devices></domain>`) {
		t.Fatal("padded YES was marked")
	}
	if !blankVideoPrimary(`<domain><devices><video><model type="virtio" primary="yes"/></video><video><model type="qxl"/></video></devices></domain>`) {
		t.Fatal("a second adapter without primary was not marked")
	}
	if blankVideoPrimary(`<domain><devices><video><model type="virtio" primary="yes"/></video></devices></domain>`) {
		t.Fatal("primary yes was marked")
	}
	if blankVideoPrimary(`<domain><devices><video><model type="QXL" primary=" Yes "/></video></devices></domain>`) {
		t.Fatal("padded Yes was marked")
	}
	if blankVideoPrimary(`<domain><devices><video><model type="virtio" primary="yes"/></video><video><model/></video></devices></domain>`) {
		t.Fatal("a model-less second video was marked")
	}
	if blankVideoPrimary(`<domain><devices></devices></domain>`) {
		t.Fatal("missing video was marked")
	}
	if blankVideoPrimary(`<domain><devices><video><model/></video></devices></domain>`) {
		t.Fatal("video without a model was marked")
	}
	if blankVideoPrimary("<not") {
		t.Fatal("invalid XML was marked")
	}
	if blankVideoPrimary("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersBlankVideoPrimary(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"BlankVideoPrimary": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankvideoprimary", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"显卡没有写明主显卡", "primary", "引导输出", "不改显卡", "data-tip", "显示头", "文本模式"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankvideoprimary", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "主显卡已写成 yes") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
