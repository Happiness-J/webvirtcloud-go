package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestPanicsWithoutAlias(t *testing.T) {
	if panicsWithoutAlias(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a panic device was marked")
	}
	if panicsWithoutAlias(`<domain><devices><panic model="isa"></panic></devices></domain>`) != nil {
		t.Fatal("omitted alias was marked")
	}
	for _, name := range []string{"panic1", "panic_1", "panic-1", "panic.1", "A.b_C-9"} {
		if panicsWithoutAlias(`<domain><devices><panic model="isa"><alias name="`+name+`"></alias></panic></devices></domain>`) != nil {
			t.Fatalf("usable alias %q was marked", name)
		}
	}
	blank := panicsWithoutAlias(`<domain><devices><panic model="isa"><alias name=""></alias></panic></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "isa" {
		t.Fatalf("blank alias = %+v", blank)
	}
	spaces := panicsWithoutAlias(`<domain><devices><panic model="pvpanic"><alias name="  "></alias></panic></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "pvpanic" {
		t.Fatalf("spaced alias = %+v", spaces)
	}
	slash := panicsWithoutAlias(`<domain><devices><panic model="hyperv"><alias name="panic/1"></alias></panic></devices></domain>`)
	if len(slash) != 1 || slash[0].Model != "hyperv" {
		t.Fatalf("slash alias = %+v", slash)
	}
	space := panicsWithoutAlias(`<domain><devices><panic model="s390"><alias name="panic 1"></alias></panic></devices></domain>`)
	if len(space) != 1 || space[0].Model != "s390" {
		t.Fatalf("space alias = %+v", space)
	}
	missingName := panicsWithoutAlias(`<domain><devices><panic model="isa"><alias></alias></panic></devices></domain>`)
	if len(missingName) != 1 || missingName[0].Model != "isa" {
		t.Fatalf("missing name = %+v", missingName)
	}
	unnamed := panicsWithoutAlias(`<domain><devices><panic><alias name=""></alias></panic></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed panic = %+v", unnamed)
	}
	mixed := panicsWithoutAlias(`<domain><devices><panic model="isa"><alias name="panic1"></alias></panic><panic model="pvpanic"><alias name=""></alias></panic><panic model="hyperv"></panic></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "pvpanic" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if panicsWithoutAlias(`<domain><devices><panic model="isa"><address><alias name=""></alias></address></panic></devices></domain>`) != nil {
		t.Fatal("nested alias was treated as the panic alias")
	}
	if panicsWithoutAlias(`<domain><devices><watchdog model="i6300esb"><alias name=""></alias></watchdog></devices></domain>`) != nil {
		t.Fatal("watchdog was marked as a panic device")
	}
	if panicsWithoutAlias(`<domain><panic model="isa"><alias name=""></alias></panic></domain>`) != nil {
		t.Fatal("panic outside devices was marked")
	}
	if panicsWithoutAlias(`<domain><features><vmcoreinfo state="on"/></features></domain>`) != nil {
		t.Fatal("vmcoreinfo without a panic device was marked")
	}
	if panicsWithoutAlias("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if panicsWithoutAlias("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingPanicAlias(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingPanicAliases": []missingPanicAlias{{Model: "isa"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingpanicalias", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明崩溃通知别名", "isa", "未写型号", "alias", "不改设备", "data-tip", "没有写明崩溃通知型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingpanicalias", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些崩溃通知已填写 alias") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "崩溃通知别名已由字母、数字、下划线、连字符或点组成") {
		t.Fatal("empty state did not explain a usable alias")
	}
}
