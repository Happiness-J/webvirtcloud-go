package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestBlankVideoAccel2D(t *testing.T) {
	if !blankVideoAccel2D(`<domain><devices><video><model type="virtio"/></video></devices></domain>`) {
		t.Fatal("virtio without accel2d was not marked")
	}
	if !blankVideoAccel2D(`<domain><devices><video><model type="qxl" vram="65536" accel3d="yes" edid="on"/></video></devices></domain>`) {
		t.Fatal("model with vram, accel3d, and edid but no accel2d was not marked")
	}
	if !blankVideoAccel2D(`<domain><devices><video><model type="vga" accel2d=""/></video></devices></domain>`) {
		t.Fatal("empty accel2d was not marked")
	}
	if !blankVideoAccel2D(`<domain><devices><video><model type="vga" accel2d="  "/></video></devices></domain>`) {
		t.Fatal("padded empty accel2d was not marked")
	}
	if !blankVideoAccel2D(`<domain><devices><video><model type="virtio" accel2d="off"/></video></devices></domain>`) {
		t.Fatal("accel2d off was not marked")
	}
	if blankVideoAccel2D(`<domain><devices><video><model type="qxl" accel2d=" YES "/></video></devices></domain>`) {
		t.Fatal("padded YES was marked")
	}
	if !blankVideoAccel2D(`<domain><devices><video><model type="virtio" accel2d="yes"/></video><video><model type="qxl"/></video></devices></domain>`) {
		t.Fatal("a second adapter without accel2d was not marked")
	}
	if blankVideoAccel2D(`<domain><devices><video><model type="virtio" accel2d="yes"/></video></devices></domain>`) {
		t.Fatal("accel2d yes was marked")
	}
	if blankVideoAccel2D(`<domain><devices><video><model type="QXL" accel2d=" Yes "/></video></devices></domain>`) {
		t.Fatal("padded Yes was marked")
	}
	if blankVideoAccel2D(`<domain><devices><video><model type="virtio" accel2d="yes"/></video><video><model/></video></devices></domain>`) {
		t.Fatal("a model-less second video was marked")
	}
	if blankVideoAccel2D(`<domain><devices></devices></domain>`) {
		t.Fatal("missing video was marked")
	}
	if blankVideoAccel2D(`<domain><devices><video><model/></video></devices></domain>`) {
		t.Fatal("video without a model was marked")
	}
	if blankVideoAccel2D("<not") {
		t.Fatal("invalid XML was marked")
	}
	if blankVideoAccel2D("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersBlankVideoAccel2D(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"BlankVideoAccel2D": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankvideoaccel2d", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"显卡没有打开二维加速", "accel2d", "软件路径", "不改显卡", "data-tip", "三维加速", "显存"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankvideoaccel2d", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "二维加速已写成 yes") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
