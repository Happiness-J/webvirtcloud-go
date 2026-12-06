package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestParallelsWithoutType(t *testing.T) {
	if parallelsWithoutType(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a parallel device was marked")
	}
	if !parallelsWithoutType(`<domain><devices><parallel></parallel></devices></domain>`) {
		t.Fatal("parallel without a type was not marked")
	}
	if !parallelsWithoutType(`<domain><devices><parallel type="other"></parallel></devices></domain>`) {
		t.Fatal("unknown type was not marked")
	}
	for _, kind := range []string{"pty", "file", "tcp", "unix", "dev"} {
		if parallelsWithoutType(`<domain><devices><parallel type="` + kind + `"></parallel></devices></domain>`) {
			t.Fatalf("%s was marked", kind)
		}
	}
	if !parallelsWithoutType(`<domain><devices><serial type="pty"><target type="isa-serial"></target></serial><parallel></parallel></devices></domain>`) {
		t.Fatal("serial beside an untyped parallel was not marked")
	}
	if parallelsWithoutType(`<domain><devices><serial type="pty"><target type="isa-serial"></target></serial></devices></domain>`) {
		t.Fatal("serial without a parallel device was marked")
	}
	if parallelsWithoutType("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if parallelsWithoutType("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingParallelType(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingParallelType": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingparalleltype", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明并口类型", "parallel", "type", "不改并口", "data-tip", "没有写明串口目标类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingparalleltype", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有并口") {
		t.Fatal("empty data rendered the missing notice")
	}
}
