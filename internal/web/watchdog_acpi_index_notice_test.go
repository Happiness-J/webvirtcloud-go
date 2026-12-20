package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestWatchdogsWithoutACPIIndex(t *testing.T) {
	if watchdogsWithoutACPIIndex(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a watchdog was marked")
	}
	if watchdogsWithoutACPIIndex(`<domain><devices><watchdog model="i6300esb"></watchdog></devices></domain>`) != nil {
		t.Fatal("omitted acpi was marked")
	}
	if watchdogsWithoutACPIIndex(`<domain><devices><watchdog model="i6300esb"><acpi></acpi></watchdog></devices></domain>`) != nil {
		t.Fatal("omitted index was marked")
	}
	for _, index := range []string{"0", "1", "12", " 7 "} {
		if watchdogsWithoutACPIIndex(`<domain><devices><watchdog model="i6300esb"><acpi index="`+index+`"></acpi></watchdog></devices></domain>`) != nil {
			t.Fatalf("usable index %q was marked", index)
		}
	}
	blank := watchdogsWithoutACPIIndex(`<domain><devices><watchdog model="i6300esb"><acpi index=""></acpi></watchdog></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "i6300esb" {
		t.Fatalf("blank index = %+v", blank)
	}
	spaces := watchdogsWithoutACPIIndex(`<domain><devices><watchdog model="ib700"><acpi index="  "></acpi></watchdog></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "ib700" {
		t.Fatalf("spaced index = %+v", spaces)
	}
	negative := watchdogsWithoutACPIIndex(`<domain><devices><watchdog model="diag288"><acpi index="-1"></acpi></watchdog></devices></domain>`)
	if len(negative) != 1 || negative[0].Model != "diag288" {
		t.Fatalf("negative index = %+v", negative)
	}
	fraction := watchdogsWithoutACPIIndex(`<domain><devices><watchdog model="itco"><acpi index="1.5"></acpi></watchdog></devices></domain>`)
	if len(fraction) != 1 || fraction[0].Model != "itco" {
		t.Fatalf("fraction index = %+v", fraction)
	}
	unnamed := watchdogsWithoutACPIIndex(`<domain><devices><watchdog><acpi index=""></acpi></watchdog></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed watchdog = %+v", unnamed)
	}
	mixed := watchdogsWithoutACPIIndex(`<domain><devices><watchdog model="i6300esb"><acpi index="0"></acpi></watchdog><watchdog model="ib700"><acpi index=""></acpi></watchdog><watchdog model="itco"></watchdog></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "ib700" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if watchdogsWithoutACPIIndex(`<domain><devices><watchdog model="i6300esb"><alias name="wd1"><acpi index=""></acpi></alias></watchdog></devices></domain>`) != nil {
		t.Fatal("nested index was treated as the watchdog ACPI index")
	}
	if watchdogsWithoutACPIIndex(`<domain><devices><watchdog model="i6300esb"><alias name="wd1"></alias></watchdog></devices></domain>`) != nil {
		t.Fatal("alias was treated as an ACPI index")
	}
	if watchdogsWithoutACPIIndex(`<domain><devices><rng model="virtio"><acpi index=""></acpi></rng></devices></domain>`) != nil {
		t.Fatal("rng was marked as a watchdog")
	}
	if watchdogsWithoutACPIIndex(`<domain><watchdog model="i6300esb"><acpi index=""></acpi></watchdog></domain>`) != nil {
		t.Fatal("watchdog outside devices was marked")
	}
	if watchdogsWithoutACPIIndex("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if watchdogsWithoutACPIIndex("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingWatchdogACPIIndex(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingWatchdogACPIIndexes": []missingWatchdogACPIIndex{{Model: "i6300esb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingwatchdogacpiindex", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明看门狗 ACPI 序号", "acpi index", "非负整数", "不改看门狗", "data-tip", "没有写明看门狗别名", "i6300esb", "未写型号", "不显示序号"} {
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
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingwatchdogacpiindex", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些看门狗已填写 acpi index") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "看门狗 ACPI 序号已是非负整数，没有填写 index，没有看门狗，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
