package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestConsolesWithoutTargetType(t *testing.T) {
	if consolesWithoutTargetType(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a console was marked")
	}
	if !consolesWithoutTargetType(`<domain><devices><console type="pty"></console></devices></domain>`) {
		t.Fatal("console without a target type was not marked")
	}
	if !consolesWithoutTargetType(`<domain><devices><console type="pty"><target type="other"></target></console></devices></domain>`) {
		t.Fatal("unknown target type was not marked")
	}
	for _, kind := range []string{"serial", "virtio", "xen", "sclp"} {
		if consolesWithoutTargetType(`<domain><devices><console type="pty"><target type="` + kind + `"></target></console></devices></domain>`) {
			t.Fatalf("%s was marked", kind)
		}
	}
	if !consolesWithoutTargetType(`<domain><devices><graphics type="vnc"></graphics><console type="pty"></console></devices></domain>`) {
		t.Fatal("graphics beside an untyped console was not marked")
	}
	if consolesWithoutTargetType(`<domain><devices><graphics type="vnc"></graphics></devices></domain>`) {
		t.Fatal("graphics without a text console was marked")
	}
	if consolesWithoutTargetType("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if consolesWithoutTargetType("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingConsoleTargetType(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingConsoleTargetType": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingconsoletargettype", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文本控制台目标类型", "target", "type", "不改控制台", "data-tip", "没有写明图形控制台类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingconsoletargettype", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有文本控制台") {
		t.Fatal("empty data rendered the missing notice")
	}
}
