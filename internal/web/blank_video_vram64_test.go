package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestBlankVideoVRAM64(t *testing.T) {
	if !blankVideoVRAM64(`<domain><devices><video><model type="virtio"/></video></devices></domain>`) {
		t.Fatal("virtio without vram64 was not marked")
	}
	if !blankVideoVRAM64(`<domain><devices><video><model type="qxl" vram="65536" vgamem="16384"/></video></devices></domain>`) {
		t.Fatal("model with vram and vgamem but no vram64 was not marked")
	}
	if !blankVideoVRAM64(`<domain><devices><video><model type="vga" vram64=""/></video></devices></domain>`) {
		t.Fatal("empty vram64 was not marked")
	}
	if !blankVideoVRAM64(`<domain><devices><video><model type="vga" vram64="  "/></video></devices></domain>`) {
		t.Fatal("padded empty vram64 was not marked")
	}
	if !blankVideoVRAM64(`<domain><devices><video><model type="virtio" vram64="0"/></video></devices></domain>`) {
		t.Fatal("zero vram64 was not marked")
	}
	if !blankVideoVRAM64(`<domain><devices><video><model type="virtio" vram64="-1"/></video></devices></domain>`) {
		t.Fatal("negative vram64 was not marked")
	}
	if !blankVideoVRAM64(`<domain><devices><video><model type="qxl" vram64="default"/></video></devices></domain>`) {
		t.Fatal("non-numeric vram64 was not marked")
	}
	if !blankVideoVRAM64(`<domain><devices><video><model type="virtio" vram64="65536"/></video><video><model type="qxl"/></video></devices></domain>`) {
		t.Fatal("a second adapter without vram64 was not marked")
	}
	if blankVideoVRAM64(`<domain><devices><video><model type="qxl" vram64="65536"/></video></devices></domain>`) {
		t.Fatal("positive vram64 was marked")
	}
	if blankVideoVRAM64(`<domain><devices><video><model type="QXL" vram64=" 8192 "/></video></devices></domain>`) {
		t.Fatal("padded positive vram64 was marked")
	}
	if blankVideoVRAM64(`<domain><devices><video><model type="virtio" vram64="16384"/></video><video><model/></video></devices></domain>`) {
		t.Fatal("a model-less second video was marked")
	}
	if blankVideoVRAM64(`<domain><devices></devices></domain>`) {
		t.Fatal("missing video was marked")
	}
	if blankVideoVRAM64(`<domain><devices><video><model/></video></devices></domain>`) {
		t.Fatal("video without a model was marked")
	}
	if blankVideoVRAM64("<not") {
		t.Fatal("invalid XML was marked")
	}
	if blankVideoVRAM64("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersBlankVideoVRAM64(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"BlankVideoVRAM64": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankvideovram64", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"显卡没有写明 64 位显存", "vram64", "64 位显存窗口", "不改显卡", "data-tip", "显存 64K", "写明显存"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankvideovram64", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "64 位显存已填写") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
