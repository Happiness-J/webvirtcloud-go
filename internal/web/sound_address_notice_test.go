package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestSoundsWithoutAddress(t *testing.T) {
	if soundsWithoutAddress(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without sound was marked")
	}
	missing := soundsWithoutAddress(`<domain><devices><sound model="ich9"></sound></devices></domain>`)
	if len(missing) != 1 || missing[0].Model != "ich9" {
		t.Fatal("sound without an address was not marked")
	}
	blank := soundsWithoutAddress(`<domain><devices><sound model="virtio"><address type="  "></address></sound></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "virtio" {
		t.Fatal("blank address type was not marked")
	}
	unnamed := soundsWithoutAddress(`<domain><devices><sound></sound></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatal("sound without a model or address was not marked")
	}
	if soundsWithoutAddress(`<domain><devices><sound model="ac97"><address type="pci"></address></sound></devices></domain>`) != nil {
		t.Fatal("sound with an address type was marked")
	}
	mixed := soundsWithoutAddress(`<domain><devices><sound model="ich6"><address type="pci"></address></sound><sound model="usb"></sound></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "usb" {
		t.Fatal("one unset address among addressed cards was not marked")
	}
	if soundsWithoutAddress("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if soundsWithoutAddress("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingSoundAddress(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingSoundAddresses": []missingSoundAddress{{Model: "ich9"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsoundaddress", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明声卡地址", "address", "不改声卡", "data-tip", "没有写明声卡型号", "ich9", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsoundaddress", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些声卡没有填写 address") {
		t.Fatal("empty data rendered the missing notice")
	}
}
