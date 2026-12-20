package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestWatchdogsWithoutAlias(t *testing.T) {
	if watchdogsWithoutAlias(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a watchdog was marked")
	}
	if watchdogsWithoutAlias(`<domain><devices><watchdog model="i6300esb"></watchdog></devices></domain>`) != nil {
		t.Fatal("omitted alias was marked")
	}
	for _, name := range []string{"wd1", "wd_1", "wd-1", "wd.1", "A.b_C-9"} {
		if watchdogsWithoutAlias(`<domain><devices><watchdog model="i6300esb"><alias name="`+name+`"></alias></watchdog></devices></domain>`) != nil {
			t.Fatalf("usable alias %q was marked", name)
		}
	}
	blank := watchdogsWithoutAlias(`<domain><devices><watchdog model="i6300esb"><alias name=""></alias></watchdog></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "i6300esb" {
		t.Fatalf("blank alias = %+v", blank)
	}
	spaces := watchdogsWithoutAlias(`<domain><devices><watchdog model="ib700"><alias name="  "></alias></watchdog></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "ib700" {
		t.Fatalf("spaced alias = %+v", spaces)
	}
	slash := watchdogsWithoutAlias(`<domain><devices><watchdog model="diag288"><alias name="wd/1"></alias></watchdog></devices></domain>`)
	if len(slash) != 1 || slash[0].Model != "diag288" {
		t.Fatalf("slash alias = %+v", slash)
	}
	space := watchdogsWithoutAlias(`<domain><devices><watchdog model="itco"><alias name="wd 1"></alias></watchdog></devices></domain>`)
	if len(space) != 1 || space[0].Model != "itco" {
		t.Fatalf("space alias = %+v", space)
	}
	missingName := watchdogsWithoutAlias(`<domain><devices><watchdog model="i6300esb"><alias></alias></watchdog></devices></domain>`)
	if len(missingName) != 1 || missingName[0].Model != "i6300esb" {
		t.Fatalf("missing name = %+v", missingName)
	}
	unnamed := watchdogsWithoutAlias(`<domain><devices><watchdog><alias name=""></alias></watchdog></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed watchdog = %+v", unnamed)
	}
	mixed := watchdogsWithoutAlias(`<domain><devices><watchdog model="i6300esb"><alias name="wd1"></alias></watchdog><watchdog model="ib700"><alias name=""></alias></watchdog><watchdog model="itco"></watchdog></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "ib700" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if watchdogsWithoutAlias(`<domain><devices><watchdog model="i6300esb"><source><alias name=""></alias></source></watchdog></devices></domain>`) != nil {
		t.Fatal("nested alias was treated as the watchdog alias")
	}
	if watchdogsWithoutAlias(`<domain><devices><rng model="virtio"><alias name=""></alias></rng></devices></domain>`) != nil {
		t.Fatal("rng was marked as a watchdog")
	}
	if watchdogsWithoutAlias(`<domain><watchdog model="i6300esb"><alias name=""></alias></watchdog></domain>`) != nil {
		t.Fatal("watchdog outside devices was marked")
	}
	if watchdogsWithoutAlias("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if watchdogsWithoutAlias("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingWatchdogAlias(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingWatchdogAliases": []missingWatchdogAlias{{Model: "i6300esb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingwatchdogalias", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明看门狗别名", "i6300esb", "未写型号", "alias", "不改看门狗", "data-tip", "没有写明看门狗型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingwatchdogalias", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些看门狗已填写 alias") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "看门狗别名已由字母、数字、下划线、连字符或点组成") {
		t.Fatal("empty state did not explain a usable alias")
	}
}
