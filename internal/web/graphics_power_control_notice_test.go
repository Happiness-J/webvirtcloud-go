package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutPowerControl(t *testing.T) {
	if graphicsWithoutPowerControl(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if graphicsWithoutPowerControl(`<domain><devices><graphics type="vnc" compression="maybe"></graphics></devices></domain>`) {
		t.Fatal("omitted power control was marked")
	}
	if !graphicsWithoutPowerControl(`<domain><devices><graphics type="vnc" powerControl=""></graphics></devices></domain>`) {
		t.Fatal("blank power control was not marked")
	}
	if !graphicsWithoutPowerControl(`<domain><devices><graphics type="vnc" powerControl="  "></graphics></devices></domain>`) {
		t.Fatal("padded blank power control was not marked")
	}
	for _, value := range []string{"on", "off", "maybe"} {
		if !graphicsWithoutPowerControl(`<domain><devices><graphics type="vnc" compression="auto" powerControl="` + value + `"></graphics></devices></domain>`) {
			t.Fatalf("power control %q was not marked", value)
		}
	}
	for _, value := range []string{"yes", "no", " Yes ", "NO"} {
		if graphicsWithoutPowerControl(`<domain><devices><graphics type="vnc" powerControl="` + value + `"></graphics></devices></domain>`) {
			t.Fatalf("known power control %q was marked", value)
		}
	}
	if !graphicsWithoutPowerControl(`<domain><devices><graphics type="vnc" powerControl="yes"></graphics><graphics type="spice" powerControl="maybe"></graphics></devices></domain>`) {
		t.Fatal("a second console with an invalid power control was not marked")
	}
	if graphicsWithoutPowerControl("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if graphicsWithoutPowerControl("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingGraphicsPowerControl(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsPowerControl": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicspowercontrol", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台电源控制", "powerControl", "yes", "no", "不改控制台", "data-tip", "没有写明图形控制台压缩"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicspowercontrol", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "电源控制已写成 yes 或 no") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
