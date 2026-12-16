package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestSmartcardsWithoutAlias(t *testing.T) {
	if smartcardsWithoutAlias(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a smartcard was marked")
	}
	if smartcardsWithoutAlias(`<domain><devices><smartcard mode="host"></smartcard></devices></domain>`) != nil {
		t.Fatal("omitted alias was marked")
	}
	for _, name := range []string{"card1", "card_1", "card-1", "card.1", "A.b_C-9"} {
		if smartcardsWithoutAlias(`<domain><devices><smartcard mode="host"><alias name="`+name+`"></alias></smartcard></devices></domain>`) != nil {
			t.Fatalf("usable alias %q was marked", name)
		}
	}
	blank := smartcardsWithoutAlias(`<domain><devices><smartcard mode="host"><alias name=""></alias></smartcard></devices></domain>`)
	if len(blank) != 1 || blank[0].Mode != "host" {
		t.Fatalf("blank alias = %+v", blank)
	}
	spaces := smartcardsWithoutAlias(`<domain><devices><smartcard mode="passthrough"><alias name="  "></alias></smartcard></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Mode != "passthrough" {
		t.Fatalf("spaced alias = %+v", spaces)
	}
	slash := smartcardsWithoutAlias(`<domain><devices><smartcard mode="host-certificates"><alias name="card/1"></alias></smartcard></devices></domain>`)
	if len(slash) != 1 || slash[0].Mode != "host-certificates" {
		t.Fatalf("slash alias = %+v", slash)
	}
	space := smartcardsWithoutAlias(`<domain><devices><smartcard mode="host"><alias name="card 1"></alias></smartcard></devices></domain>`)
	if len(space) != 1 || space[0].Mode != "host" {
		t.Fatalf("space alias = %+v", space)
	}
	missingName := smartcardsWithoutAlias(`<domain><devices><smartcard mode="host"><alias></alias></smartcard></devices></domain>`)
	if len(missingName) != 1 || missingName[0].Mode != "host" {
		t.Fatalf("missing name = %+v", missingName)
	}
	unnamed := smartcardsWithoutAlias(`<domain><devices><smartcard><alias name=""></alias></smartcard></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Mode != "" {
		t.Fatalf("unnamed smartcard = %+v", unnamed)
	}
	mixed := smartcardsWithoutAlias(`<domain><devices><smartcard mode="host"><alias name="card1"></alias></smartcard><smartcard mode="passthrough"><alias name=""></alias></smartcard><smartcard mode="host-certificates"></smartcard></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Mode != "passthrough" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if smartcardsWithoutAlias(`<domain><devices><smartcard mode="host"><source><alias name=""></alias></source></smartcard></devices></domain>`) != nil {
		t.Fatal("nested alias was treated as the smartcard alias")
	}
	if smartcardsWithoutAlias(`<domain><devices><rng model="virtio"><alias name=""></alias></rng></devices></domain>`) != nil {
		t.Fatal("rng was marked as a smartcard")
	}
	if smartcardsWithoutAlias(`<domain><smartcard mode="host"><alias name=""></alias></smartcard></domain>`) != nil {
		t.Fatal("smartcard outside devices was marked")
	}
	if smartcardsWithoutAlias("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if smartcardsWithoutAlias("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingSmartcardAlias(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingSmartcardAliases": []missingSmartcardAlias{{Mode: "host"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsmartcardalias", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明智能卡别名", "host", "未写模式", "alias", "不改设备", "data-tip", "没有写明智能卡模式"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsmartcardalias", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些智能卡已填写 alias") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "智能卡别名已由字母、数字、下划线、连字符或点组成") {
		t.Fatal("empty state did not explain a usable alias")
	}
}
