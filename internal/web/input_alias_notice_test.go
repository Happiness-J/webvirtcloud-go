package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInputsWithoutAlias(t *testing.T) {
	if inputsWithoutAlias(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an input device was marked")
	}
	if inputsWithoutAlias(`<domain><devices><input type="tablet" bus="usb"></input></devices></domain>`) != nil {
		t.Fatal("omitted alias was marked")
	}
	for _, value := range []string{"input0", "ua-input", "input.0", "input_1"} {
		if inputsWithoutAlias(`<domain><devices><input type="mouse"><alias name="`+value+`"></alias></input></devices></domain>`) != nil {
			t.Fatalf("usable alias %q was marked", value)
		}
	}
	blank := inputsWithoutAlias(`<domain><devices><input type="tablet"><alias name=""></alias></input></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "tablet" {
		t.Fatalf("blank alias = %+v", blank)
	}
	missingName := inputsWithoutAlias(`<domain><devices><input type="keyboard"><alias></alias></input></devices></domain>`)
	if len(missingName) != 1 || missingName[0].Type != "keyboard" {
		t.Fatalf("missing alias name = %+v", missingName)
	}
	padded := inputsWithoutAlias(`<domain><devices><input type="mouse"><alias name=" input0 "></alias></input></devices></domain>`)
	if len(padded) != 1 || padded[0].Type != "mouse" {
		t.Fatalf("padded alias = %+v", padded)
	}
	spaced := inputsWithoutAlias(`<domain><devices><input type="evdev"><alias name="input 0"></alias></input></devices></domain>`)
	if len(spaced) != 1 || spaced[0].Type != "evdev" {
		t.Fatalf("spaced alias = %+v", spaced)
	}
	slash := inputsWithoutAlias(`<domain><devices><input type="passthrough"><alias name="input/0"></alias></input></devices></domain>`)
	if len(slash) != 1 || slash[0].Type != "passthrough" {
		t.Fatalf("slash alias = %+v", slash)
	}
	unnamed := inputsWithoutAlias(`<domain><devices><input><alias name=""></alias></input></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Type != "" {
		t.Fatalf("unnamed input = %+v", unnamed)
	}
	mixed := inputsWithoutAlias(`<domain><devices><input type="tablet"><alias name="input0"></alias></input><input type="mouse"><alias name=""></alias></input><input type="keyboard"></input></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "mouse" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if inputsWithoutAlias(`<domain><devices><input type="tablet" bus="usb"></input></devices></domain>`) != nil {
		t.Fatal("type or bus was treated as an alias")
	}
	if inputsWithoutAlias(`<domain><devices><input type="tablet"><address type="usb"><alias name=""></alias></address></input></devices></domain>`) != nil {
		t.Fatal("nested alias was treated as the input alias")
	}
	if inputsWithoutAlias(`<domain><devices><hub type="usb"><alias name=""></alias></hub></devices></domain>`) != nil {
		t.Fatal("hub was marked as an input")
	}
	if inputsWithoutAlias(`<domain><input type="tablet"><alias name=""></alias></input></domain>`) != nil {
		t.Fatal("input outside devices was marked")
	}
	if inputsWithoutAlias("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if inputsWithoutAlias("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingInputAlias(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingInputAliases": []missingInputAlias{{Type: "tablet"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinginputalias", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明输入设备别名", "alias", "不改设备", "data-tip", "没有写明输入设备类型", "tablet", "未写类型", "不显示别名"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"ua-secret", "input/0", "name=\""} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered an alias via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinginputalias", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些输入设备已填写 alias") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "输入设备别名已由字母、数字、下划线、连字符或点组成，没有填写 alias，没有输入设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
