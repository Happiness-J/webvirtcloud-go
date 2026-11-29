package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingPointerTablet(t *testing.T) {
	xmlText := `<domain><devices>
		<input type="mouse" bus="ps2"/>
		<input type="keyboard" bus="ps2"/>
	</devices></domain>`
	got := missingPointerTablet(xmlText)
	if got == nil || got.Bus != "ps2" || got.Type != "mouse" {
		t.Fatalf("missing tablet = %#v", got)
	}
	if missingPointerTablet(`<domain><devices><input type="tablet" bus="usb"/></devices></domain>`) != nil {
		t.Fatal("usb tablet was marked")
	}
	if missingPointerTablet(`<domain><devices><input type="tablet"/></devices></domain>`) != nil {
		t.Fatal("tablet without a bus was marked")
	}
	if missingPointerTablet(`<domain><devices></devices></domain>`) == nil {
		t.Fatal("definition without a tablet was not marked")
	}
	if missingPointerTablet("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if missingPointerTablet("") != nil {
		t.Fatal("empty definition was listed")
	}
}

func TestVMDetailRendersMissingPointerTablet(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingTablet": &pointerTablet{Bus: "ps2", Type: "mouse"},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtablet", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有指针平板", "ps2", "对不齐", "不添加设备"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtablet", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已有 USB 平板指针") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
