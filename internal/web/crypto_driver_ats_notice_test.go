package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestCryptosWithoutDriverATS(t *testing.T) {
	if cryptosWithoutDriverATS(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a crypto device was marked")
	}
	if cryptosWithoutDriverATS(`<domain><devices><crypto model="virtio"></crypto></devices></domain>`) != nil {
		t.Fatal("omitted driver was marked")
	}
	if cryptosWithoutDriverATS(`<domain><devices><crypto model="virtio"><driver></driver></crypto></devices></domain>`) != nil {
		t.Fatal("omitted ats was marked")
	}
	for _, value := range []string{"on", "off", "ON", "Off"} {
		if cryptosWithoutDriverATS(`<domain><devices><crypto model="virtio"><driver ats="`+value+`"></driver></crypto></devices></domain>`) != nil {
			t.Fatalf("usable ats %q was marked", value)
		}
	}
	blank := cryptosWithoutDriverATS(`<domain><devices><crypto model="virtio"><driver ats=""></driver></crypto></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "virtio" {
		t.Fatalf("blank ats = %+v", blank)
	}
	if cryptosWithoutDriverATS(`<domain><devices><crypto model="virtio"><driver ats=" off "></driver></crypto></devices></domain>`) != nil {
		t.Fatal("trimmed ats was marked")
	}
	spaces := cryptosWithoutDriverATS(`<domain><devices><crypto model="virtio"><driver ats="  "></driver></crypto></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "virtio" {
		t.Fatalf("space-only ats = %+v", spaces)
	}
	maybe := cryptosWithoutDriverATS(`<domain><devices><crypto model="virtio"><driver ats="maybe"></driver></crypto></devices></domain>`)
	if len(maybe) != 1 || maybe[0].Model != "virtio" {
		t.Fatalf("unknown ats = %+v", maybe)
	}
	mixed := cryptosWithoutDriverATS(`<domain><devices><crypto model="virtio"><driver ats="on"></driver></crypto><crypto model="other"><driver ats=""></driver></crypto><crypto model="virtio"><driver></driver></crypto></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "other" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if cryptosWithoutDriverATS(`<domain><devices><crypto model="other"><driver packed="maybe"></driver></crypto></devices></domain>`) != nil {
		t.Fatal("model or packed was treated as ats")
	}
	if cryptosWithoutDriverATS(`<domain><devices><crypto model="virtio"><backend><driver ats=""></driver></backend></crypto></devices></domain>`) != nil {
		t.Fatal("nested ats was treated as the device ats")
	}
	if cryptosWithoutDriverATS(`<domain><devices><input type="mouse"><driver ats=""></driver></input></devices></domain>`) != nil {
		t.Fatal("input was marked as a crypto device")
	}
	unnamed := cryptosWithoutDriverATS(`<domain><devices><crypto><driver ats=""></driver></crypto></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed crypto = %+v", unnamed)
	}
	if cryptosWithoutDriverATS("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if cryptosWithoutDriverATS("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingCryptoDriverATS(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingCryptoDriverATSs": []missingCryptoDriverATS{{Model: "virtio"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcryptodriverats", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明加密设备驱动地址转换", "driver ats", "不改设备", "data-tip", "没有写明加密设备驱动 IOMMU", "virtio", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcryptodriverats", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些加密设备已填写 driver ats") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "加密设备驱动地址转换已写成 on 或 off，没有填写 ats，没有加密设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
