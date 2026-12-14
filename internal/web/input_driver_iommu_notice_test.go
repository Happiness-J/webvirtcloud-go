package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInputsWithoutDriverIOMMU(t *testing.T) {
	if inputsWithoutDriverIOMMU(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an input device was marked")
	}
	if inputsWithoutDriverIOMMU(`<domain><devices><input type="tablet" bus="usb"></input></devices></domain>`) != nil {
		t.Fatal("omitted driver was marked")
	}
	if inputsWithoutDriverIOMMU(`<domain><devices><input type="mouse"><driver></driver></input></devices></domain>`) != nil {
		t.Fatal("omitted iommu was marked")
	}
	for _, value := range []string{"on", "off", "ON", "Off"} {
		if inputsWithoutDriverIOMMU(`<domain><devices><input type="keyboard"><driver iommu="`+value+`"></driver></input></devices></domain>`) != nil {
			t.Fatalf("usable iommu %q was marked", value)
		}
	}
	blank := inputsWithoutDriverIOMMU(`<domain><devices><input type="tablet"><driver iommu=""></driver></input></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "tablet" {
		t.Fatalf("blank iommu = %+v", blank)
	}
	if inputsWithoutDriverIOMMU(`<domain><devices><input type="mouse"><driver iommu=" off "></driver></input></devices></domain>`) != nil {
		t.Fatal("trimmed iommu was marked")
	}
	spaces := inputsWithoutDriverIOMMU(`<domain><devices><input type="keyboard"><driver iommu="  "></driver></input></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "keyboard" {
		t.Fatalf("space-only iommu = %+v", spaces)
	}
	maybe := inputsWithoutDriverIOMMU(`<domain><devices><input type="mouse"><driver iommu="maybe"></driver></input></devices></domain>`)
	if len(maybe) != 1 || maybe[0].Type != "mouse" {
		t.Fatalf("unknown iommu = %+v", maybe)
	}
	mixed := inputsWithoutDriverIOMMU(`<domain><devices><input type="tablet"><driver iommu="on"></driver></input><input type="mouse"><driver iommu=""></driver></input><input type="keyboard"><driver></driver></input></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "mouse" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if inputsWithoutDriverIOMMU(`<domain><devices><input type="mouse" grabToggle="other"><driver packed="maybe"></driver></input></devices></domain>`) != nil {
		t.Fatal("grab toggle or packed was treated as iommu")
	}
	if inputsWithoutDriverIOMMU(`<domain><devices><input type="mouse"><source><dev><driver iommu=""></driver></dev></source></input></devices></domain>`) != nil {
		t.Fatal("nested iommu was treated as the device iommu")
	}
	if inputsWithoutDriverIOMMU(`<domain><devices><disk device="disk"><driver iommu=""></driver></disk></devices></domain>`) != nil {
		t.Fatal("disk was marked as an input device")
	}
	unnamed := inputsWithoutDriverIOMMU(`<domain><devices><input><driver iommu=""></driver></input></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Type != "" {
		t.Fatalf("unnamed input = %+v", unnamed)
	}
	if inputsWithoutDriverIOMMU("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if inputsWithoutDriverIOMMU("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingInputDriverIOMMU(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingInputDriverIOMMUs": []missingInputDriverIOMMU{{Type: "tablet"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinginputdriveriommu", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明输入设备驱动 IOMMU", "driver iommu", "不改设备", "data-tip", "没有写明输入设备抓取策略", "tablet", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinginputdriveriommu", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些输入设备已填写 driver iommu") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "输入设备驱动 IOMMU 已写成 on 或 off，没有填写 iommu，没有输入设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
