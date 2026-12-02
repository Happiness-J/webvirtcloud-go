package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestBlankVideoRenderNode(t *testing.T) {
	if !blankVideoRenderNode(`<domain><devices><video><model type="virtio"/></video></devices></domain>`) {
		t.Fatal("virtio without rendernode was not marked")
	}
	if !blankVideoRenderNode(`<domain><devices><video><model type="qxl" accel3d="yes" accel2d="yes"/></video></devices></domain>`) {
		t.Fatal("model with acceleration but no rendernode was not marked")
	}
	if !blankVideoRenderNode(`<domain><devices><video><model type="vga" rendernode=""/></video></devices></domain>`) {
		t.Fatal("empty rendernode was not marked")
	}
	if !blankVideoRenderNode(`<domain><devices><video><model type="vga" rendernode="  "/></video></devices></domain>`) {
		t.Fatal("padded empty rendernode was not marked")
	}
	if !blankVideoRenderNode(`<domain><devices><video><model type="virtio" rendernode="/dev/dri/renderD128"/></video><video><model type="qxl"/></video></devices></domain>`) {
		t.Fatal("a second adapter without rendernode was not marked")
	}
	if blankVideoRenderNode(`<domain><devices><video><model type="virtio" rendernode="/dev/dri/renderD128"/></video></devices></domain>`) {
		t.Fatal("named rendernode was marked")
	}
	if blankVideoRenderNode(`<domain><devices><video><model type="QXL" rendernode=" /dev/dri/renderD129 "/></video></devices></domain>`) {
		t.Fatal("padded rendernode was marked")
	}
	if blankVideoRenderNode(`<domain><devices><video><model type="virtio" rendernode="/dev/dri/renderD128"/></video><video><model/></video></devices></domain>`) {
		t.Fatal("a model-less second video was marked")
	}
	if blankVideoRenderNode(`<domain><devices></devices></domain>`) {
		t.Fatal("missing video was marked")
	}
	if blankVideoRenderNode(`<domain><devices><video><model/></video></devices></domain>`) {
		t.Fatal("video without a model was marked")
	}
	if blankVideoRenderNode("<not") {
		t.Fatal("invalid XML was marked")
	}
	if blankVideoRenderNode("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersBlankVideoRenderNode(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"BlankVideoRenderNode": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankvideorendernode", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"显卡没有写明渲染节点", "rendernode", "默认节点", "不改显卡", "data-tip", "三维加速", "二维加速"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankvideorendernode", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "渲染节点已填写") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
