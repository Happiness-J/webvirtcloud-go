package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHubsWithoutAlias(t *testing.T) {
	if hubsWithoutAlias(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a hub was marked")
	}
	if hubsWithoutAlias(`<domain><devices><hub type="usb"></hub></devices></domain>`) != nil {
		t.Fatal("omitted alias was marked")
	}
	for _, value := range []string{"hub0", "ua-hub", "hub.0", "hub_1"} {
		if hubsWithoutAlias(`<domain><devices><hub type="usb"><alias name="`+value+`"></alias></hub></devices></domain>`) != nil {
			t.Fatalf("usable alias %q was marked", value)
		}
	}
	blank := hubsWithoutAlias(`<domain><devices><hub type="usb"><alias name=""></alias></hub></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "usb" {
		t.Fatalf("blank alias = %+v", blank)
	}
	missingName := hubsWithoutAlias(`<domain><devices><hub type="usb"><alias></alias></hub></devices></domain>`)
	if len(missingName) != 1 || missingName[0].Type != "usb" {
		t.Fatalf("missing alias name = %+v", missingName)
	}
	padded := hubsWithoutAlias(`<domain><devices><hub type="usb"><alias name=" hub0 "></alias></hub></devices></domain>`)
	if len(padded) != 1 || padded[0].Type != "usb" {
		t.Fatalf("padded alias = %+v", padded)
	}
	spaced := hubsWithoutAlias(`<domain><devices><hub type="usb"><alias name="hub 0"></alias></hub></devices></domain>`)
	if len(spaced) != 1 || spaced[0].Type != "usb" {
		t.Fatalf("spaced alias = %+v", spaced)
	}
	slash := hubsWithoutAlias(`<domain><devices><hub type="usb"><alias name="hub/0"></alias></hub></devices></domain>`)
	if len(slash) != 1 || slash[0].Type != "usb" {
		t.Fatalf("slash alias = %+v", slash)
	}
	unnamed := hubsWithoutAlias(`<domain><devices><hub><alias name=""></alias></hub></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Type != "" {
		t.Fatalf("unnamed hub = %+v", unnamed)
	}
	mixed := hubsWithoutAlias(`<domain><devices><hub type="usb"><alias name="hub0"></alias></hub><hub type="pci"><alias name=""></alias></hub><hub type="usb"></hub></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "pci" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hubsWithoutAlias(`<domain><devices><hub type="usb"><address type="usb"></address></hub></devices></domain>`) != nil {
		t.Fatal("type or address was treated as an alias")
	}
	if hubsWithoutAlias(`<domain><devices><hub type="usb"><address type="usb"><alias name=""></alias></address></hub></devices></domain>`) != nil {
		t.Fatal("nested alias was treated as the hub alias")
	}
	if hubsWithoutAlias(`<domain><devices><rng model="virtio"><alias name=""></alias></rng></devices></domain>`) != nil {
		t.Fatal("rng was marked as a hub")
	}
	if hubsWithoutAlias(`<domain><hub type="usb"><alias name=""></alias></hub></domain>`) != nil {
		t.Fatal("hub outside devices was marked")
	}
	if hubsWithoutAlias("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hubsWithoutAlias("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHubAlias(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHubAliases": []missingHubAlias{{Type: "usb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghubalias", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明集线器别名", "alias", "不改集线器", "data-tip", "没有写明集线器类型", "usb", "未写类型", "不显示别名"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"ua-secret", "hub/0", "name=\""} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered an alias via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghubalias", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些集线器已填写 alias") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "集线器别名已由字母、数字、下划线、连字符或点组成，没有填写 alias，没有集线器，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
