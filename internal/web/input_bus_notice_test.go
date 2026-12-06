package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInputsWithoutBus(t *testing.T) {
	if inputsWithoutBus(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without an input device was marked")
	}
	if !inputsWithoutBus(`<domain><devices><input type="tablet"></input></devices></domain>`) {
		t.Fatal("tablet without a bus was not marked")
	}
	if !inputsWithoutBus(`<domain><devices><input type="mouse" bus="other"></input></devices></domain>`) {
		t.Fatal("unknown bus was not marked")
	}
	for _, bus := range []string{"ps2", "usb", "xen", "virtio"} {
		if inputsWithoutBus(`<domain><devices><input type="keyboard" bus="` + bus + `"></input></devices></domain>`) {
			t.Fatalf("%s was marked", bus)
		}
	}
	if !inputsWithoutBus(`<domain><devices><input type="tablet" bus="usb"></input><input type="mouse"></input></devices></domain>`) {
		t.Fatal("one input without a bus was not marked")
	}
	if inputsWithoutBus("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if inputsWithoutBus("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingInputBus(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingInputBus": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinginputbus", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明输入设备总线", "bus", "不改设备", "data-tip", "没有指针平板"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinginputbus", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有输入设备") {
		t.Fatal("empty data rendered the missing notice")
	}
}
