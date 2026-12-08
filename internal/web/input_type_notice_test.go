package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInputsWithoutType(t *testing.T) {
	if inputsWithoutType(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without an input device was marked")
	}
	if !inputsWithoutType(`<domain><devices><input bus="usb"></input></devices></domain>`) {
		t.Fatal("input without a type was not marked")
	}
	if !inputsWithoutType(`<domain><devices><input type="  " bus="usb"></input></devices></domain>`) {
		t.Fatal("blank type was not marked")
	}
	if !inputsWithoutType(`<domain><devices><input type="other" bus="usb"></input></devices></domain>`) {
		t.Fatal("unknown type was not marked")
	}
	for _, kind := range []string{"tablet", "mouse", "keyboard", "passthrough", "evdev"} {
		if inputsWithoutType(`<domain><devices><input type="` + kind + `" bus="usb"></input></devices></domain>`) {
			t.Fatalf("%s was marked", kind)
		}
	}
	if !inputsWithoutType(`<domain><devices><input type="tablet" bus="usb"></input><input bus="ps2"></input></devices></domain>`) {
		t.Fatal("one unset type among known types was not marked")
	}
	if inputsWithoutType(`<domain><devices><input type="tablet"></input></devices></domain>`) {
		t.Fatal("known type without a bus was marked")
	}
	if inputsWithoutType("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if inputsWithoutType("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingInputType(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingInputType": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinginputtype", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明输入设备类型", "type", "tablet", "evdev", "不改设备", "data-tip", "没有写明输入设备总线"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinginputtype", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有输入设备，但没有把 type") {
		t.Fatal("empty data rendered the missing notice")
	}
}
