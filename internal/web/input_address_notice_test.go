package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInputsWithoutAddress(t *testing.T) {
	if inputsWithoutAddress(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an input device was marked")
	}
	missing := inputsWithoutAddress(`<domain><devices><input type="tablet" bus="usb"></input></devices></domain>`)
	if len(missing) != 1 || missing[0].Label != "tablet · usb" {
		t.Fatalf("input without an address type was not marked: %#v", missing)
	}
	blank := inputsWithoutAddress(`<domain><devices><input type="keyboard" bus="ps2"><address type="  "></address></input></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "keyboard · ps2" {
		t.Fatal("blank address type was not marked")
	}
	unnamed := inputsWithoutAddress(`<domain><devices><input></input></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatal("input without a type or address was not marked")
	}
	if inputsWithoutAddress(`<domain><devices><input type="mouse" bus="usb"><address type="usb"></address></input></devices></domain>`) != nil {
		t.Fatal("input with an address type was marked")
	}
	mixed := inputsWithoutAddress(`<domain><devices><input type="tablet" bus="usb"><address type="usb"></address></input><input type="mouse" bus="virtio"></input></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "mouse · virtio" {
		t.Fatal("one unset address among addressed devices was not marked")
	}
	if inputsWithoutAddress(`<domain><devices><video><model type="virtio"></model></video></devices></domain>`) != nil {
		t.Fatal("video device was marked as an input")
	}
	if inputsWithoutAddress("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if inputsWithoutAddress("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingInputAddress(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingInputAddresses": []missingInputAddress{{Label: "tablet · usb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinginputaddress", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明输入设备地址", "address type", "不改设备", "data-tip", "没有写明输入设备类型", "tablet · usb", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinginputaddress", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些输入设备没有填写 address type") {
		t.Fatal("empty data rendered the missing notice")
	}
}
