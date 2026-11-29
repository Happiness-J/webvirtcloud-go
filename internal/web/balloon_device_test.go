package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingMemoryBalloon(t *testing.T) {
	none := `<domain><devices><memballoon model="none"/></devices></domain>`
	got := missingMemoryBalloon(none)
	if got == nil || got.Model != "none" {
		t.Fatalf("disabled balloon = %#v", got)
	}
	if missingMemoryBalloon(`<domain><devices></devices></domain>`) == nil {
		t.Fatal("definition without a balloon was not marked")
	}
	if missingMemoryBalloon(`<domain><devices><memballoon model="virtio"/></devices></domain>`) != nil {
		t.Fatal("virtio balloon was marked")
	}
	if missingMemoryBalloon(`<domain><devices><memballoon/></devices></domain>`) != nil {
		t.Fatal("default balloon model was marked")
	}
	xen := missingMemoryBalloon(`<domain><devices><memballoon model="xen"/></devices></domain>`)
	if xen == nil || xen.Model != "xen" {
		t.Fatalf("non-virtio balloon = %#v", xen)
	}
	if missingMemoryBalloon("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if missingMemoryBalloon("") != nil {
		t.Fatal("empty definition was listed")
	}
}

func TestVMDetailRendersMissingMemoryBalloon(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingBalloon": &memoryBalloon{Model: "none"},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingballoon", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"内存气球没有开启", "none", "空闲内存", "不添加"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingballoon", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已开启 virtio 内存气球") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
