package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestBlankVideoVGAConf(t *testing.T) {
	if !blankVideoVGAConf(`<domain><devices><video><model type="virtio"/></video></devices></domain>`) {
		t.Fatal("virtio without vgaconf was not marked")
	}
	if !blankVideoVGAConf(`<domain><devices><video><model type="qxl" vram="65536" heads="1" vgamem="16"/></video></devices></domain>`) {
		t.Fatal("model with vram, heads, and vgamem but no vgaconf was not marked")
	}
	if !blankVideoVGAConf(`<domain><devices><video><model type="vga" vgaconf=""/></video></devices></domain>`) {
		t.Fatal("empty vgaconf was not marked")
	}
	if !blankVideoVGAConf(`<domain><devices><video><model type="vga" vgaconf="  "/></video></devices></domain>`) {
		t.Fatal("padded empty vgaconf was not marked")
	}
	if blankVideoVGAConf(`<domain><devices><video><model type="virtio" vgaconf="io"/></video></devices></domain>`) {
		t.Fatal("stated vgaconf was marked")
	}
	if blankVideoVGAConf(`<domain><devices><video><model type="qxl" vgaconf=" on " vram="65536" heads="2"/></video></devices></domain>`) {
		t.Fatal("padded vgaconf was marked")
	}
	if blankVideoVGAConf(`<domain><devices></devices></domain>`) {
		t.Fatal("missing video was marked")
	}
	if blankVideoVGAConf(`<domain><devices><video><model/></video></devices></domain>`) {
		t.Fatal("video without a model was marked")
	}
	if blankVideoVGAConf("<not") {
		t.Fatal("invalid XML was marked")
	}
	if blankVideoVGAConf("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersBlankVideoVGAConf(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"BlankVideoVGAConf": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankvideovgaconf", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"显卡没有写明文本模式", "vgaconf", "文本控制台", "默认", "不改显卡", "data-tip", "模拟型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankvideovgaconf", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "文本模式已填写") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
