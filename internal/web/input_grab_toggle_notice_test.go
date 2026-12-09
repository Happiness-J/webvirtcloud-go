package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInputsWithoutGrabToggle(t *testing.T) {
	if inputsWithoutGrabToggle(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without input was marked")
	}
	if inputsWithoutGrabToggle(`<domain><devices><input type="tablet" bus="usb"></input></devices></domain>`) {
		t.Fatal("omitted grabToggle was marked")
	}
	if !inputsWithoutGrabToggle(`<domain><devices><input type="mouse" grabToggle=""></input></devices></domain>`) {
		t.Fatal("blank grabToggle was not marked")
	}
	if !inputsWithoutGrabToggle(`<domain><devices><input type="mouse" grabToggle="  "></input></devices></domain>`) {
		t.Fatal("padded blank grabToggle was not marked")
	}
	for _, value := range []string{"ctrl", "alt-ctrl", "maybe"} {
		if !inputsWithoutGrabToggle(`<domain><devices><input type="keyboard" grabToggle="` + value + `"></input></devices></domain>`) {
			t.Fatalf("grabToggle %q was not marked", value)
		}
	}
	for _, value := range []string{"ctrl-ctrl", "alt-alt", "shift-shift", "meta-meta", "scrolllock", " Ctrl-Ctrl "} {
		if inputsWithoutGrabToggle(`<domain><devices><input type="mouse" grabToggle="` + value + `"></input></devices></domain>`) {
			t.Fatalf("known grabToggle %q was marked", value)
		}
	}
	if !inputsWithoutGrabToggle(`<domain><devices><input type="mouse" grabToggle="ctrl-ctrl"></input><input type="keyboard" grabToggle="other"></input></devices></domain>`) {
		t.Fatal("a second input with an invalid grabToggle was not marked")
	}
	if inputsWithoutGrabToggle("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if inputsWithoutGrabToggle("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingInputGrabToggle(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingInputGrabToggle": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinginputgrabtoggle", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明输入设备抓取策略", "grabToggle", "ctrl-ctrl", "scrolllock", "不改设备", "data-tip", "没有写明输入设备抓取"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinginputgrabtoggle", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "抓取策略已写明") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
