package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVSocksWithoutAddress(t *testing.T) {
	if vsocksWithoutAddress(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a vsock was marked")
	}
	missing := vsocksWithoutAddress(`<domain><devices><vsock model="virtio"><cid address="3"></cid></vsock></devices></domain>`)
	if len(missing) != 1 || missing[0].Model != "virtio" {
		t.Fatal("vsock without an address type was not marked")
	}
	blank := vsocksWithoutAddress(`<domain><devices><vsock model="virtio"><address type="  "></address></vsock></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "virtio" {
		t.Fatal("blank address type was not marked")
	}
	unnamed := vsocksWithoutAddress(`<domain><devices><vsock></vsock></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatal("vsock without a model or address type was not marked")
	}
	if vsocksWithoutAddress(`<domain><devices><vsock model="virtio"><cid auto="yes"></cid><address type="pci"></address></vsock></devices></domain>`) != nil {
		t.Fatal("vsock with an address type was marked")
	}
	mixed := vsocksWithoutAddress(`<domain><devices><vsock model="virtio"><address type="pci"></address></vsock><vsock model="virtio-non-transitional"></vsock></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "virtio-non-transitional" {
		t.Fatal("one unset address among addressed devices was not marked")
	}
	if vsocksWithoutAddress(`<domain><devices><channel type="unix"><target type="virtio" name="org.qemu.guest_agent.0"></target></channel></devices></domain>`) != nil {
		t.Fatal("virtio channel was marked as a vsock")
	}
	if vsocksWithoutAddress("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if vsocksWithoutAddress("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingVsockAddress(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingVsockAddresses": []missingVsockAddress{{Model: "virtio"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvsockaddress", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明客户机套接字地址", "address type", "不改设备", "data-tip", "没有写明客户机套接字标识", "virtio", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvsockaddress", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些客户机套接字没有填写 address type") {
		t.Fatal("empty data rendered the missing notice")
	}
}
