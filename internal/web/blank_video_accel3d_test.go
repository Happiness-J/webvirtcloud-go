package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestBlankVideoAccel3D(t *testing.T) {
	if !blankVideoAccel3D(`<domain><devices><video><model type="virtio"/></video></devices></domain>`) {
		t.Fatal("virtio without accel3d was not marked")
	}
	if !blankVideoAccel3D(`<domain><devices><video><model type="qxl" vram="65536" heads="1" vgamem="16" vgaconf="io" primary="yes"/></video></devices></domain>`) {
		t.Fatal("model with vram, heads, vgamem, vgaconf, and primary but no accel3d was not marked")
	}
	if !blankVideoAccel3D(`<domain><devices><video><model type="vga" accel3d=""/></video></devices></domain>`) {
		t.Fatal("empty accel3d was not marked")
	}
	if !blankVideoAccel3D(`<domain><devices><video><model type="vga" accel3d="  "/></video></devices></domain>`) {
		t.Fatal("padded empty accel3d was not marked")
	}
	if !blankVideoAccel3D(`<domain><devices><video><model type="virtio" accel3d="no"/></video></devices></domain>`) {
		t.Fatal("accel3d no was not marked")
	}
	if blankVideoAccel3D(`<domain><devices><video><model type="qxl" accel3d=" YES "/></video></devices></domain>`) {
		t.Fatal("padded YES was marked")
	}
	if !blankVideoAccel3D(`<domain><devices><video><model type="virtio" accel3d="yes"/></video><video><model type="qxl"/></video></devices></domain>`) {
		t.Fatal("a second adapter without accel3d was not marked")
	}
	if blankVideoAccel3D(`<domain><devices><video><model type="virtio" accel3d="yes"/></video></devices></domain>`) {
		t.Fatal("accel3d yes was marked")
	}
	if blankVideoAccel3D(`<domain><devices><video><model type="QXL" accel3d=" Yes "/></video></devices></domain>`) {
		t.Fatal("padded Yes was marked")
	}
	if blankVideoAccel3D(`<domain><devices><video><model type="virtio" accel3d="yes"/></video><video><model/></video></devices></domain>`) {
		t.Fatal("a model-less second video was marked")
	}
	if blankVideoAccel3D(`<domain><devices></devices></domain>`) {
		t.Fatal("missing video was marked")
	}
	if blankVideoAccel3D(`<domain><devices><video><model/></video></devices></domain>`) {
		t.Fatal("video without a model was marked")
	}
	if blankVideoAccel3D("<not") {
		t.Fatal("invalid XML was marked")
	}
	if blankVideoAccel3D("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersBlankVideoAccel3D(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"BlankVideoAccel3D": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankvideoaccel3d", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"显卡没有打开三维加速", "accel3d", "软件绘制", "不改显卡", "data-tip", "显存", "主显卡"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankvideoaccel3d", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "三维加速已写成 yes") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
