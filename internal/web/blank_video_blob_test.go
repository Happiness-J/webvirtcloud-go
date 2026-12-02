package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestBlankVideoBlob(t *testing.T) {
	if !blankVideoBlob(`<domain><devices><video><model type="virtio"/></video></devices></domain>`) {
		t.Fatal("virtio without blob was not marked")
	}
	if !blankVideoBlob(`<domain><devices><video><model type="virtio" blob="off"/></video></devices></domain>`) {
		t.Fatal("blob off was not marked")
	}
	if !blankVideoBlob(`<domain><devices><video><model type=" VIRTIO " blob="  "/></video></devices></domain>`) {
		t.Fatal("blank blob was not marked")
	}
	if !blankVideoBlob(`<domain><devices><video><model type="virtio" blob="on"/></video><video><model type="virtio" blob="off"/></video></devices></domain>`) {
		t.Fatal("a second virtio adapter without blob on was not marked")
	}
	if blankVideoBlob(`<domain><devices><video><model type="virtio" blob="on"/></video></devices></domain>`) {
		t.Fatal("blob on was marked")
	}
	if blankVideoBlob(`<domain><devices><video><model type="virtio" blob="ON"/></video></devices></domain>`) {
		t.Fatal("uppercase blob on was marked")
	}
	if blankVideoBlob(`<domain><devices><video><model type="qxl"/></video></devices></domain>`) {
		t.Fatal("non-virtio adapter was marked")
	}
	if blankVideoBlob(`<domain><devices><video><model type="vga" blob="off"/></video></devices></domain>`) {
		t.Fatal("non-virtio adapter with blob off was marked")
	}
	if blankVideoBlob(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without video was marked")
	}
	if blankVideoBlob("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if blankVideoBlob("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersBlankVideoBlob(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"BlankVideoBlob": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankvideoblob", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"显卡没有打开显示缓冲", "blob", "客户机驱动", "不改显卡", "data-tip", "三维加速", "渲染节点"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankvideoblob", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已打开显示缓冲") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
