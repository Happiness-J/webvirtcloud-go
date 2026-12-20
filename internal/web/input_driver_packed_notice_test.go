package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInputsWithoutDriverPacked(t *testing.T) {
	if inputsWithoutDriverPacked(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an input device was marked")
	}
	if inputsWithoutDriverPacked(`<domain><devices><input type="tablet" bus="usb"></input></devices></domain>`) != nil {
		t.Fatal("omitted driver was marked")
	}
	if inputsWithoutDriverPacked(`<domain><devices><input type="mouse"><driver></driver></input></devices></domain>`) != nil {
		t.Fatal("omitted packed was marked")
	}
	for _, value := range []string{"on", "off", "ON", "Off"} {
		if inputsWithoutDriverPacked(`<domain><devices><input type="keyboard"><driver packed="`+value+`"></driver></input></devices></domain>`) != nil {
			t.Fatalf("usable packed %q was marked", value)
		}
	}
	blank := inputsWithoutDriverPacked(`<domain><devices><input type="tablet"><driver packed=""></driver></input></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "tablet" {
		t.Fatalf("blank packed = %+v", blank)
	}
	if inputsWithoutDriverPacked(`<domain><devices><input type="mouse"><driver packed=" off "></driver></input></devices></domain>`) != nil {
		t.Fatal("trimmed packed was marked")
	}
	spaces := inputsWithoutDriverPacked(`<domain><devices><input type="keyboard"><driver packed="  "></driver></input></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "keyboard" {
		t.Fatalf("space-only packed = %+v", spaces)
	}
	maybe := inputsWithoutDriverPacked(`<domain><devices><input type="mouse"><driver packed="maybe"></driver></input></devices></domain>`)
	if len(maybe) != 1 || maybe[0].Type != "mouse" {
		t.Fatalf("unknown packed = %+v", maybe)
	}
	mixed := inputsWithoutDriverPacked(`<domain><devices><input type="tablet"><driver packed="on"></driver></input><input type="mouse"><driver packed=""></driver></input><input type="keyboard"><driver></driver></input></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "mouse" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if inputsWithoutDriverPacked(`<domain><devices><input type="mouse"><driver grabToggle="maybe"></driver></input></devices></domain>`) != nil {
		t.Fatal("grab policy was treated as packed")
	}
	if inputsWithoutDriverPacked(`<domain><devices><input type="mouse"><source><dev><driver packed=""></driver></dev></source></input></devices></domain>`) != nil {
		t.Fatal("nested packed was treated as the device packed")
	}
	if inputsWithoutDriverPacked(`<domain><devices><disk device="disk"><driver packed=""></driver></disk></devices></domain>`) != nil {
		t.Fatal("disk was marked as an input device")
	}
	unnamed := inputsWithoutDriverPacked(`<domain><devices><input><driver packed=""></driver></input></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Type != "" {
		t.Fatalf("unnamed input = %+v", unnamed)
	}
	if inputsWithoutDriverPacked("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if inputsWithoutDriverPacked("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingInputDriverPacked(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingInputDriverPackeds": []missingInputDriverPacked{{Type: "tablet"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinginputdriverpacked", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明输入设备驱动打包", "driver packed", "不改设备", "data-tip", "没有写明输入设备抓取策略", "tablet", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinginputdriverpacked", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些输入设备已填写 driver packed") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "输入设备驱动打包已写成 on 或 off，没有填写 packed，没有输入设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
