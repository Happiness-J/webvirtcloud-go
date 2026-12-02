package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestBlankVideoEDID(t *testing.T) {
	if !blankVideoEDID(`<domain><devices><video><model type="virtio"/></video></devices></domain>`) {
		t.Fatal("virtio without edid was not marked")
	}
	if !blankVideoEDID(`<domain><devices><video><model type="qxl" heads="1" primary="yes" accel3d="yes"/></video></devices></domain>`) {
		t.Fatal("model with heads, primary, and accel3d but no edid was not marked")
	}
	if !blankVideoEDID(`<domain><devices><video><model type="vga" edid=""/></video></devices></domain>`) {
		t.Fatal("empty edid was not marked")
	}
	if !blankVideoEDID(`<domain><devices><video><model type="vga" edid="  "/></video></devices></domain>`) {
		t.Fatal("padded empty edid was not marked")
	}
	if !blankVideoEDID(`<domain><devices><video><model type="virtio" edid="off"/></video></devices></domain>`) {
		t.Fatal("edid off was not marked")
	}
	if blankVideoEDID(`<domain><devices><video><model type="qxl" edid=" ON "/></video></devices></domain>`) {
		t.Fatal("padded ON was marked")
	}
	if !blankVideoEDID(`<domain><devices><video><model type="virtio" edid="on"/></video><video><model type="qxl"/></video></devices></domain>`) {
		t.Fatal("a second adapter without edid was not marked")
	}
	if blankVideoEDID(`<domain><devices><video><model type="virtio" edid="on"/></video></devices></domain>`) {
		t.Fatal("edid on was marked")
	}
	if blankVideoEDID(`<domain><devices><video><model type="QXL" edid=" On "/></video></devices></domain>`) {
		t.Fatal("padded On was marked")
	}
	if blankVideoEDID(`<domain><devices><video><model type="virtio" edid="on"/></video><video><model/></video></devices></domain>`) {
		t.Fatal("a model-less second video was marked")
	}
	if blankVideoEDID(`<domain><devices></devices></domain>`) {
		t.Fatal("missing video was marked")
	}
	if blankVideoEDID(`<domain><devices><video><model/></video></devices></domain>`) {
		t.Fatal("video without a model was marked")
	}
	if blankVideoEDID("<not") {
		t.Fatal("invalid XML was marked")
	}
	if blankVideoEDID("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersBlankVideoEDID(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"BlankVideoEDID": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankvideoedid", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"显卡没有打开显示器标识", "edid", "显示器标识", "不改显卡", "data-tip", "显示头", "主显卡"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankvideoedid", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "显示器标识已写成 on") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
