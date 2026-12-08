package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestSerialsWithoutType(t *testing.T) {
	if serialsWithoutType(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a serial device was marked")
	}
	if !serialsWithoutType(`<domain><devices><serial><target type="isa-serial" port="0"></target></serial></devices></domain>`) {
		t.Fatal("serial without a type was not marked")
	}
	if !serialsWithoutType(`<domain><devices><serial type="  "><target type="isa-serial"></target></serial></devices></domain>`) {
		t.Fatal("blank type was not marked")
	}
	if !serialsWithoutType(`<domain><devices><serial type="other"><target type="isa-serial"></target></serial></devices></domain>`) {
		t.Fatal("unknown type was not marked")
	}
	for _, kind := range []string{"pty", "file", "tcp", "unix", "dev", "null"} {
		if serialsWithoutType(`<domain><devices><serial type="` + kind + `"><target type="isa-serial"></target></serial></devices></domain>`) {
			t.Fatalf("%s was marked", kind)
		}
	}
	if !serialsWithoutType(`<domain><devices><serial type="pty"><target type="isa-serial"></target></serial><serial><target type="usb-serial"></target></serial></devices></domain>`) {
		t.Fatal("one unset type among known types was not marked")
	}
	if serialsWithoutType(`<domain><devices><serial type="pty"></serial></devices></domain>`) {
		t.Fatal("known type without a target type was marked")
	}
	if serialsWithoutType("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if serialsWithoutType("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingSerialType(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingSerialType": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingserialtype", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明串口类型", "type", "pty", "tcp", "不改串口", "data-tip", "没有写明串口目标类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingserialtype", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有串口，但没有把 type") {
		t.Fatal("empty data rendered the missing notice")
	}
}
