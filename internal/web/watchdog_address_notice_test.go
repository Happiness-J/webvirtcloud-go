package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestWatchdogsWithoutAddress(t *testing.T) {
	if watchdogsWithoutAddress(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a watchdog was marked")
	}
	if watchdogsWithoutAddress(`<domain><devices><panic model="isa"></panic></devices></domain>`) != nil {
		t.Fatal("panic device was marked as a watchdog")
	}
	missing := watchdogsWithoutAddress(`<domain><devices><watchdog model="i6300esb"></watchdog></devices></domain>`)
	if len(missing) != 1 || missing[0].Model != "i6300esb" {
		t.Fatalf("watchdog without an address type was not marked: %#v", missing)
	}
	blank := watchdogsWithoutAddress(`<domain><devices><watchdog model="ib700"><address type="  "></address></watchdog></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "ib700" {
		t.Fatal("blank address type was not marked")
	}
	unnamed := watchdogsWithoutAddress(`<domain><devices><watchdog></watchdog></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatal("watchdog without a model or address was not marked")
	}
	if watchdogsWithoutAddress(`<domain><devices><watchdog model="diag288"><address type="isa"></address></watchdog></devices></domain>`) != nil {
		t.Fatal("watchdog with an address type was marked")
	}
	mixed := watchdogsWithoutAddress(`<domain><devices><watchdog model="i6300esb"><address type="pci"></address></watchdog><watchdog model="itco"></watchdog></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "itco" {
		t.Fatal("one unset address among addressed watchdogs was not marked")
	}
	if watchdogsWithoutAddress(`<domain><devices><input type="tablet" bus="usb"></input></devices></domain>`) != nil {
		t.Fatal("input device was marked as a watchdog")
	}
	if watchdogsWithoutAddress("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if watchdogsWithoutAddress("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingWatchdogAddress(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingWatchdogAddresses": []missingWatchdogAddress{{Model: "i6300esb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingwatchdogaddress", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明看门狗地址", "address type", "不改看门狗", "data-tip", "没有写明看门狗型号", "i6300esb", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingwatchdogaddress", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些看门狗没有填写 address type") {
		t.Fatal("empty data rendered the missing notice")
	}
}
