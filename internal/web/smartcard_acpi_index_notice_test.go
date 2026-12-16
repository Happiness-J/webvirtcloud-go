package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestSmartcardsWithoutACPIIndex(t *testing.T) {
	if smartcardsWithoutACPIIndex(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a smartcard was marked")
	}
	if smartcardsWithoutACPIIndex(`<domain><devices><smartcard mode="host"></smartcard></devices></domain>`) != nil {
		t.Fatal("omitted acpi was marked")
	}
	if smartcardsWithoutACPIIndex(`<domain><devices><smartcard mode="host"><acpi></acpi></smartcard></devices></domain>`) != nil {
		t.Fatal("acpi without index was marked")
	}
	for _, value := range []string{"0", "1", "12", " 32 "} {
		if smartcardsWithoutACPIIndex(`<domain><devices><smartcard mode="host"><acpi index="`+value+`"></acpi></smartcard></devices></domain>`) != nil {
			t.Fatalf("usable acpi index %q was marked", value)
		}
	}
	blank := smartcardsWithoutACPIIndex(`<domain><devices><smartcard mode="host"><acpi index=""></acpi></smartcard></devices></domain>`)
	if len(blank) != 1 || blank[0].Mode != "host" {
		t.Fatalf("blank acpi index = %+v", blank)
	}
	padded := smartcardsWithoutACPIIndex(`<domain><devices><smartcard mode=" passthrough "><acpi index="  "></acpi></smartcard></devices></domain>`)
	if len(padded) != 1 || padded[0].Mode != "passthrough" {
		t.Fatalf("padded acpi index = %+v", padded)
	}
	plus := smartcardsWithoutACPIIndex(`<domain><devices><smartcard mode="host"><acpi index="+1"></acpi></smartcard></devices></domain>`)
	if len(plus) != 1 || plus[0].Mode != "host" {
		t.Fatalf("plus = %+v", plus)
	}
	negative := smartcardsWithoutACPIIndex(`<domain><devices><smartcard mode="host-certificates"><acpi index="-1"></acpi></smartcard></devices></domain>`)
	if len(negative) != 1 || negative[0].Mode != "host-certificates" {
		t.Fatalf("negative = %+v", negative)
	}
	fraction := smartcardsWithoutACPIIndex(`<domain><devices><smartcard mode="host"><acpi index="1.5"></acpi></smartcard></devices></domain>`)
	if len(fraction) != 1 || fraction[0].Mode != "host" {
		t.Fatalf("fraction = %+v", fraction)
	}
	unnamed := smartcardsWithoutACPIIndex(`<domain><devices><smartcard><acpi index=""></acpi></smartcard></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Mode != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	mixed := smartcardsWithoutACPIIndex(`<domain><devices><smartcard mode="host"><acpi index="0"></acpi></smartcard><smartcard mode="passthrough"><acpi index="no"></acpi></smartcard><smartcard mode="host"><alias name="card0"></alias></smartcard></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Mode != "passthrough" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if smartcardsWithoutACPIIndex(`<domain><devices><smartcard mode="host"><alias name="card0"></alias></smartcard></devices></domain>`) != nil {
		t.Fatal("alias was treated as an acpi index")
	}
	if smartcardsWithoutACPIIndex(`<domain><devices><smartcard mode="host"><source><acpi index=""></acpi></source></smartcard></devices></domain>`) != nil {
		t.Fatal("nested index was marked")
	}
	if smartcardsWithoutACPIIndex(`<domain><devices><rng model="virtio"><acpi index=""></acpi></rng></devices></domain>`) != nil {
		t.Fatal("another device was marked as a smartcard")
	}
	if smartcardsWithoutACPIIndex(`<domain><smartcard mode="host"><acpi index=""></acpi></smartcard></domain>`) != nil {
		t.Fatal("smartcard outside devices was marked")
	}
	if smartcardsWithoutACPIIndex("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if smartcardsWithoutACPIIndex("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingSmartcardACPIIndex(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingSmartcardACPIIndexes": []missingSmartcardACPIIndex{{Mode: "host"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsmartcardacpiindex", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明智能卡 ACPI 序号", "acpi index", "非负整数", "不改设备", "data-tip", "没有写明智能卡模式", "host", "未写模式", "不显示序号"} {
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
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsmartcardacpiindex", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些智能卡已填写 acpi index") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "智能卡 ACPI 序号已是非负整数，没有填写 index，没有智能卡，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
