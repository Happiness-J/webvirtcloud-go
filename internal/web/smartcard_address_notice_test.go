package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestSmartcardsWithoutAddress(t *testing.T) {
	if smartcardsWithoutAddress(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a smartcard was marked")
	}
	missing := smartcardsWithoutAddress(`<domain><devices><smartcard mode="passthrough"></smartcard></devices></domain>`)
	if len(missing) != 1 || missing[0].Mode != "passthrough" {
		t.Fatal("smartcard without an address type was not marked")
	}
	blank := smartcardsWithoutAddress(`<domain><devices><smartcard mode="host"><address type="  "></address></smartcard></devices></domain>`)
	if len(blank) != 1 || blank[0].Mode != "host" {
		t.Fatal("blank address type was not marked")
	}
	unnamed := smartcardsWithoutAddress(`<domain><devices><smartcard></smartcard></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Mode != "" {
		t.Fatal("smartcard without a mode or address was not marked")
	}
	if smartcardsWithoutAddress(`<domain><devices><smartcard mode="host-certificates"><address type="ccid"></address></smartcard></devices></domain>`) != nil {
		t.Fatal("smartcard with an address type was marked")
	}
	mixed := smartcardsWithoutAddress(`<domain><devices><smartcard mode="host"><address type="ccid"></address></smartcard><smartcard mode="passthrough"></smartcard></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Mode != "passthrough" {
		t.Fatal("one unset address among addressed cards was not marked")
	}
	if smartcardsWithoutAddress(`<domain><devices><rng model="virtio"></rng></devices></domain>`) != nil {
		t.Fatal("rng device was marked as a smartcard")
	}
	if smartcardsWithoutAddress("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if smartcardsWithoutAddress("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingSmartcardAddress(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingSmartcardAddresses": []missingSmartcardAddress{{Mode: "passthrough"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsmartcardaddress", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明智能卡地址", "address type", "不改设备", "data-tip", "没有写明智能卡模式", "passthrough", "未写模式"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsmartcardaddress", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些智能卡没有填写 address type") {
		t.Fatal("empty data rendered the missing notice")
	}
}
