package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInputsWithoutDriverPagePerVQ(t *testing.T) {
	if inputsWithoutDriverPagePerVQ(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an input device was marked")
	}
	if inputsWithoutDriverPagePerVQ(`<domain><devices><input type="tablet" bus="usb"></input></devices></domain>`) != nil {
		t.Fatal("omitted driver was marked")
	}
	if inputsWithoutDriverPagePerVQ(`<domain><devices><input type="mouse"><driver></driver></input></devices></domain>`) != nil {
		t.Fatal("omitted page_per_vq was marked")
	}
	for _, value := range []string{"on", "off", "ON", "Off"} {
		if inputsWithoutDriverPagePerVQ(`<domain><devices><input type="keyboard"><driver page_per_vq="`+value+`"></driver></input></devices></domain>`) != nil {
			t.Fatalf("usable page_per_vq %q was marked", value)
		}
	}
	blank := inputsWithoutDriverPagePerVQ(`<domain><devices><input type="tablet"><driver page_per_vq=""></driver></input></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "tablet" {
		t.Fatalf("blank page_per_vq = %+v", blank)
	}
	if inputsWithoutDriverPagePerVQ(`<domain><devices><input type="mouse"><driver page_per_vq=" off "></driver></input></devices></domain>`) != nil {
		t.Fatal("trimmed page_per_vq was marked")
	}
	spaces := inputsWithoutDriverPagePerVQ(`<domain><devices><input type="keyboard"><driver page_per_vq="  "></driver></input></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "keyboard" {
		t.Fatalf("space-only page_per_vq = %+v", spaces)
	}
	maybe := inputsWithoutDriverPagePerVQ(`<domain><devices><input type="mouse"><driver page_per_vq="maybe"></driver></input></devices></domain>`)
	if len(maybe) != 1 || maybe[0].Type != "mouse" {
		t.Fatalf("unknown page_per_vq = %+v", maybe)
	}
	mixed := inputsWithoutDriverPagePerVQ(`<domain><devices><input type="tablet"><driver page_per_vq="on"></driver></input><input type="mouse"><driver page_per_vq=""></driver></input><input type="keyboard"><driver></driver></input></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "mouse" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if inputsWithoutDriverPagePerVQ(`<domain><devices><input type="mouse"><driver grabToggle="maybe"></driver></input></devices></domain>`) != nil {
		t.Fatal("grab policy was treated as page_per_vq")
	}
	if inputsWithoutDriverPagePerVQ(`<domain><devices><input type="mouse"><source><dev><driver page_per_vq=""></driver></dev></source></input></devices></domain>`) != nil {
		t.Fatal("nested page_per_vq was treated as the device page_per_vq")
	}
	if inputsWithoutDriverPagePerVQ(`<domain><devices><disk device="disk"><driver page_per_vq=""></driver></disk></devices></domain>`) != nil {
		t.Fatal("disk was marked as an input device")
	}
	unnamed := inputsWithoutDriverPagePerVQ(`<domain><devices><input><driver page_per_vq=""></driver></input></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Type != "" {
		t.Fatalf("unnamed input = %+v", unnamed)
	}
	if inputsWithoutDriverPagePerVQ("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if inputsWithoutDriverPagePerVQ("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingInputDriverPagePerVQ(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingInputDriverPagePerVQs": []missingInputDriverPagePerVQ{{Type: "tablet"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinginputdriverpagepervq", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明输入设备驱动按队列分页", "driver page_per_vq", "不改设备", "data-tip", "没有写明输入设备抓取策略", "tablet", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinginputdriverpagepervq", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些输入设备已填写 driver page_per_vq") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "输入设备驱动按队列分页已写成 on 或 off，没有填写 page_per_vq，没有输入设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
