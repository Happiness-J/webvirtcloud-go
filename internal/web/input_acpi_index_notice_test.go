package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInputsWithoutACPIIndex(t *testing.T) {
	if inputsWithoutACPIIndex(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an input device was marked")
	}
	if inputsWithoutACPIIndex(`<domain><devices><input type="tablet" bus="usb"></input></devices></domain>`) != nil {
		t.Fatal("omitted acpi was marked")
	}
	if inputsWithoutACPIIndex(`<domain><devices><input type="tablet"><acpi></acpi></input></devices></domain>`) != nil {
		t.Fatal("omitted index was marked")
	}
	for _, index := range []string{"0", "1", "12", " 7 "} {
		if inputsWithoutACPIIndex(`<domain><devices><input type="mouse"><acpi index="`+index+`"></acpi></input></devices></domain>`) != nil {
			t.Fatalf("usable index %q was marked", index)
		}
	}
	blank := inputsWithoutACPIIndex(`<domain><devices><input type="tablet"><acpi index=""></acpi></input></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "tablet" {
		t.Fatalf("blank index = %+v", blank)
	}
	spaces := inputsWithoutACPIIndex(`<domain><devices><input type="keyboard"><acpi index="  "></acpi></input></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "keyboard" {
		t.Fatalf("spaced index = %+v", spaces)
	}
	negative := inputsWithoutACPIIndex(`<domain><devices><input type="mouse"><acpi index="-1"></acpi></input></devices></domain>`)
	if len(negative) != 1 || negative[0].Type != "mouse" {
		t.Fatalf("negative index = %+v", negative)
	}
	fraction := inputsWithoutACPIIndex(`<domain><devices><input type="evdev"><acpi index="1.5"></acpi></input></devices></domain>`)
	if len(fraction) != 1 || fraction[0].Type != "evdev" {
		t.Fatalf("fraction index = %+v", fraction)
	}
	unnamed := inputsWithoutACPIIndex(`<domain><devices><input><acpi index=""></acpi></input></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Type != "" {
		t.Fatalf("unnamed input = %+v", unnamed)
	}
	mixed := inputsWithoutACPIIndex(`<domain><devices><input type="tablet"><acpi index="0"></acpi></input><input type="mouse"><acpi index=""></acpi></input><input type="keyboard"></input></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "mouse" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if inputsWithoutACPIIndex(`<domain><devices><input type="tablet"><alias name="input0"><acpi index=""></acpi></alias></input></devices></domain>`) != nil {
		t.Fatal("nested index was treated as the input ACPI index")
	}
	if inputsWithoutACPIIndex(`<domain><devices><input type="tablet"><alias name="input0"></alias></input></devices></domain>`) != nil {
		t.Fatal("alias was treated as an ACPI index")
	}
	if inputsWithoutACPIIndex(`<domain><devices><watchdog model="i6300esb"><acpi index=""></acpi></watchdog></devices></domain>`) != nil {
		t.Fatal("watchdog was marked as an input")
	}
	if inputsWithoutACPIIndex(`<domain><input type="tablet"><acpi index=""></acpi></input></domain>`) != nil {
		t.Fatal("input outside devices was marked")
	}
	if inputsWithoutACPIIndex("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if inputsWithoutACPIIndex("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingInputACPIIndex(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingInputACPIIndexes": []missingInputACPIIndex{{Type: "tablet"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinginputacpiindex", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明输入设备 ACPI 序号", "acpi index", "非负整数", "不改设备", "data-tip", "没有写明输入设备别名", "tablet", "未写类型", "不显示序号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"index=\"", "-1", "1.5"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered an index via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinginputacpiindex", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些输入设备已填写 acpi index") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "输入设备 ACPI 序号已是非负整数，没有填写 index，没有输入设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
