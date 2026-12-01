package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestBlankVideoVGAMem(t *testing.T) {
	if !blankVideoVGAMem(`<domain><devices><video><model type="virtio"/></video></devices></domain>`) {
		t.Fatal("virtio without vgamem was not marked")
	}
	if !blankVideoVGAMem(`<domain><devices><video><model type="qxl" vram="65536" heads="1"/></video></devices></domain>`) {
		t.Fatal("model with vram and heads but no vgamem was not marked")
	}
	if !blankVideoVGAMem(`<domain><devices><video><model type="vga" vgamem=""/></video></devices></domain>`) {
		t.Fatal("empty vgamem was not marked")
	}
	if !blankVideoVGAMem(`<domain><devices><video><model type="vga" vgamem="  "/></video></devices></domain>`) {
		t.Fatal("padded empty vgamem was not marked")
	}
	if !blankVideoVGAMem(`<domain><devices><video><model type="vga" vgamem="0"/></video></devices></domain>`) {
		t.Fatal("zero vgamem was not marked")
	}
	if !blankVideoVGAMem(`<domain><devices><video><model type="vga" vgamem="default"/></video></devices></domain>`) {
		t.Fatal("non-numeric vgamem was not marked")
	}
	if blankVideoVGAMem(`<domain><devices><video><model type="virtio" vgamem="16"/></video></devices></domain>`) {
		t.Fatal("stated vgamem was marked")
	}
	if blankVideoVGAMem(`<domain><devices><video><model type="qxl" vgamem=" 32 " vram="65536" heads="2"/></video></devices></domain>`) {
		t.Fatal("padded positive vgamem was marked")
	}
	if blankVideoVGAMem(`<domain><devices></devices></domain>`) {
		t.Fatal("missing video was marked")
	}
	if blankVideoVGAMem(`<domain><devices><video><model/></video></devices></domain>`) {
		t.Fatal("video without a model was marked")
	}
	if blankVideoVGAMem("<not") {
		t.Fatal("invalid XML was marked")
	}
	if blankVideoVGAMem("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersBlankVideoVGAMem(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"BlankVideoVGAMem": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankvideovgamem", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"显卡没有写明显存 64K 块", "vgamem", "64K", "默认", "不改显存", "不改显示头", "data-tip", "显存", "显示头"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankvideovgamem", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "显存块已填写") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
