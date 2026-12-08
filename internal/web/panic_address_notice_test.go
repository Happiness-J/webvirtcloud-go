package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestPanicsWithoutAddress(t *testing.T) {
	if panicsWithoutAddress(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a panic device was marked")
	}
	missing := panicsWithoutAddress(`<domain><devices><panic model="isa" action="restart"></panic></devices></domain>`)
	if len(missing) != 1 || missing[0].Model != "isa" {
		t.Fatal("panic without an address type was not marked")
	}
	blank := panicsWithoutAddress(`<domain><devices><panic model="pvpanic"><address type="  "></address></panic></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "pvpanic" {
		t.Fatal("blank address type was not marked")
	}
	unnamed := panicsWithoutAddress(`<domain><devices><panic></panic></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatal("panic without a model or address was not marked")
	}
	if panicsWithoutAddress(`<domain><devices><panic model="hyperv" action="pause"><address type="isa"></address></panic></devices></domain>`) != nil {
		t.Fatal("panic with an address type was marked")
	}
	mixed := panicsWithoutAddress(`<domain><devices><panic model="isa"><address type="isa"></address></panic><panic model="s390"></panic></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "s390" {
		t.Fatal("one unset address among addressed devices was not marked")
	}
	if panicsWithoutAddress(`<domain><features><vmcoreinfo state="on"/></features></domain>`) != nil {
		t.Fatal("vmcoreinfo without a panic device was marked")
	}
	if panicsWithoutAddress("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if panicsWithoutAddress("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingPanicAddress(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingPanicAddresses": []missingPanicAddress{{Model: "isa"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingpanicaddress", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明崩溃通知地址", "address type", "不改设备", "data-tip", "没有写明崩溃通知型号", "isa", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingpanicaddress", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些崩溃通知没有填写 address type") {
		t.Fatal("empty data rendered the missing notice")
	}
}
