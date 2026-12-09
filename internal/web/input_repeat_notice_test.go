package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInputsWithoutRepeat(t *testing.T) {
	if inputsWithoutRepeat(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without an input device was marked")
	}
	if inputsWithoutRepeat(`<domain><devices><input type="keyboard" bus="ps2"></input></devices></domain>`) {
		t.Fatal("input without repeat was marked")
	}
	if !inputsWithoutRepeat(`<domain><devices><input type="keyboard" repeat=""></input></devices></domain>`) {
		t.Fatal("empty repeat was not marked")
	}
	if !inputsWithoutRepeat(`<domain><devices><input type="mouse" repeat="  "></input></devices></domain>`) {
		t.Fatal("blank repeat was not marked")
	}
	if !inputsWithoutRepeat(`<domain><devices><input type="keyboard" repeat="other"></input></devices></domain>`) {
		t.Fatal("unknown repeat was not marked")
	}
	for _, value := range []string{"on", "off", " On "} {
		if inputsWithoutRepeat(`<domain><devices><input type="keyboard" repeat="` + value + `"></input></devices></domain>`) {
			t.Fatalf("%s was marked", value)
		}
	}
	if !inputsWithoutRepeat(`<domain><devices><input type="keyboard" repeat="on"></input><input type="mouse" repeat="maybe"></input></devices></domain>`) {
		t.Fatal("one unknown repeat among known values was not marked")
	}
	if inputsWithoutRepeat("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if inputsWithoutRepeat("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingInputRepeat(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingInputRepeat": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinginputrepeat", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明输入设备重复", "repeat", "不改设备", "data-tip", "没有写明输入设备总线"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinginputrepeat", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有输入设备，但 repeat") {
		t.Fatal("empty data rendered the missing notice")
	}
}
