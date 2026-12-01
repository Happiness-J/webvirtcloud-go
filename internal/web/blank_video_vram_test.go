package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestBlankVideoVRAM(t *testing.T) {
	if !blankVideoVRAM(`<domain><devices><video><model type="virtio"/></video></devices></domain>`) {
		t.Fatal("virtio without vram was not marked")
	}
	if !blankVideoVRAM(`<domain><devices><video><model type="qxl" heads="1"/></video></devices></domain>`) {
		t.Fatal("emulated model without vram was not marked")
	}
	if !blankVideoVRAM(`<domain><devices><video><model type="vga" vram=""/></video></devices></domain>`) {
		t.Fatal("empty vram was not marked")
	}
	if !blankVideoVRAM(`<domain><devices><video><model type="vga" vram="  "/></video></devices></domain>`) {
		t.Fatal("padded empty vram was not marked")
	}
	if !blankVideoVRAM(`<domain><devices><video><model type="vga" vram="0"/></video></devices></domain>`) {
		t.Fatal("zero vram was not marked")
	}
	if !blankVideoVRAM(`<domain><devices><video><model type="vga" vram="default"/></video></devices></domain>`) {
		t.Fatal("non-numeric vram was not marked")
	}
	if blankVideoVRAM(`<domain><devices><video><model type="virtio" vram="16384"/></video></devices></domain>`) {
		t.Fatal("stated vram was marked")
	}
	if blankVideoVRAM(`<domain><devices><video><model type="qxl" vram="65536"/></video></devices></domain>`) {
		t.Fatal("emulated model with vram was marked")
	}
	if blankVideoVRAM(`<domain><devices></devices></domain>`) {
		t.Fatal("missing video was marked")
	}
	if blankVideoVRAM(`<domain><devices><video><model/></video></devices></domain>`) {
		t.Fatal("video without a model was marked")
	}
	if blankVideoVRAM("<not") {
		t.Fatal("invalid XML was marked")
	}
	if blankVideoVRAM("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersBlankVideoVRAM(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"BlankVideoVRAM": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankvideovram", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"显卡没有写明显存", "vram", "默认", "不改显存", "不改型号", "data-tip", "模拟型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankvideovram", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "显存已写明") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
