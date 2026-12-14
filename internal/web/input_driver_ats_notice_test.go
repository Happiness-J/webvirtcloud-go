package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInputsWithoutDriverATS(t *testing.T) {
	if inputsWithoutDriverATS(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an input device was marked")
	}
	if inputsWithoutDriverATS(`<domain><devices><input type="tablet" bus="usb"></input></devices></domain>`) != nil {
		t.Fatal("omitted driver was marked")
	}
	if inputsWithoutDriverATS(`<domain><devices><input type="mouse"><driver></driver></input></devices></domain>`) != nil {
		t.Fatal("omitted ats was marked")
	}
	for _, value := range []string{"on", "off", "ON", "Off"} {
		if inputsWithoutDriverATS(`<domain><devices><input type="keyboard"><driver ats="`+value+`"></driver></input></devices></domain>`) != nil {
			t.Fatalf("usable ats %q was marked", value)
		}
	}
	blank := inputsWithoutDriverATS(`<domain><devices><input type="tablet"><driver ats=""></driver></input></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "tablet" {
		t.Fatalf("blank ats = %+v", blank)
	}
	if inputsWithoutDriverATS(`<domain><devices><input type="mouse"><driver ats=" off "></driver></input></devices></domain>`) != nil {
		t.Fatal("trimmed ats was marked")
	}
	spaces := inputsWithoutDriverATS(`<domain><devices><input type="keyboard"><driver ats="  "></driver></input></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "keyboard" {
		t.Fatalf("space-only ats = %+v", spaces)
	}
	maybe := inputsWithoutDriverATS(`<domain><devices><input type="mouse"><driver ats="maybe"></driver></input></devices></domain>`)
	if len(maybe) != 1 || maybe[0].Type != "mouse" {
		t.Fatalf("unknown ats = %+v", maybe)
	}
	mixed := inputsWithoutDriverATS(`<domain><devices><input type="tablet"><driver ats="on"></driver></input><input type="mouse"><driver ats=""></driver></input><input type="keyboard"><driver></driver></input></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "mouse" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if inputsWithoutDriverATS(`<domain><devices><input type="mouse"><driver iommu="maybe"></driver></input></devices></domain>`) != nil {
		t.Fatal("driver iommu was treated as ats")
	}
	if inputsWithoutDriverATS(`<domain><devices><input type="mouse"><source><dev><driver ats=""></driver></dev></source></input></devices></domain>`) != nil {
		t.Fatal("nested ats was treated as the device ats")
	}
	if inputsWithoutDriverATS(`<domain><devices><disk device="disk"><driver ats=""></driver></disk></devices></domain>`) != nil {
		t.Fatal("disk was marked as an input device")
	}
	unnamed := inputsWithoutDriverATS(`<domain><devices><input><driver ats=""></driver></input></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Type != "" {
		t.Fatalf("unnamed input = %+v", unnamed)
	}
	if inputsWithoutDriverATS("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if inputsWithoutDriverATS("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingInputDriverATS(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingInputDriverATSs": []missingInputDriverATS{{Type: "tablet"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinginputdriverats", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明输入设备驱动地址转换", "driver ats", "不改设备", "data-tip", "没有写明输入设备驱动 IOMMU", "tablet", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinginputdriverats", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些输入设备已填写 driver ats") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "输入设备驱动地址转换已写成 on 或 off，没有填写 ats，没有输入设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
