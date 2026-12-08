package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRNGsWithoutAddress(t *testing.T) {
	if rngsWithoutAddress(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an RNG device was marked")
	}
	missing := rngsWithoutAddress(`<domain><devices><rng model="virtio"><backend model="random"/><rate bytes="1024" period="1000"/></rng></devices></domain>`)
	if len(missing) != 1 || missing[0].Model != "virtio" {
		t.Fatal("rng without an address type was not marked")
	}
	blank := rngsWithoutAddress(`<domain><devices><rng model="virtio-transitional"><address type="  "></address></rng></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "virtio-transitional" {
		t.Fatal("blank address type was not marked")
	}
	unnamed := rngsWithoutAddress(`<domain><devices><rng></rng></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatal("rng without a model or address was not marked")
	}
	if rngsWithoutAddress(`<domain><devices><rng model="virtio"><backend model="random"/><address type="pci"></address></rng></devices></domain>`) != nil {
		t.Fatal("rng with an address type was marked")
	}
	mixed := rngsWithoutAddress(`<domain><devices><rng model="virtio"><address type="pci"></address></rng><rng model="virtio-non-transitional"></rng></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "virtio-non-transitional" {
		t.Fatal("one unset address among addressed devices was not marked")
	}
	if rngsWithoutAddress(`<domain><devices><crypto model="virtio"></crypto></devices></domain>`) != nil {
		t.Fatal("crypto device was marked as an RNG")
	}
	if rngsWithoutAddress("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if rngsWithoutAddress("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingRNGAddress(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRNGAddresses": []missingRNGAddress{{Model: "virtio"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingrngaddress", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明随机数设备地址", "address type", "不改设备", "data-tip", "没有写明随机数设备型号", "virtio", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingrngaddress", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些随机数设备没有填写 address type") {
		t.Fatal("empty data rendered the missing notice")
	}
}
