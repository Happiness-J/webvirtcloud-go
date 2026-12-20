package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestShmemsWithoutMSISwitch(t *testing.T) {
	if shmemsWithoutMSISwitch(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without shared memory was marked")
	}
	if shmemsWithoutMSISwitch(`<domain><devices><shmem name="extra"><size unit="MiB">4</size></shmem></devices></domain>`) != nil {
		t.Fatal("omitted msi was marked")
	}
	for _, value := range []string{"on", "off", "ON", " Off "} {
		if shmemsWithoutMSISwitch(`<domain><devices><shmem name="extra"><msi>`+value+`</msi></shmem></devices></domain>`) != nil {
			t.Fatalf("usable msi %q was marked", value)
		}
	}
	blank := shmemsWithoutMSISwitch(`<domain><devices><shmem name="doorbell"><msi></msi></shmem></devices></domain>`)
	if len(blank) != 1 || blank[0].Name != "doorbell" {
		t.Fatalf("blank msi = %+v", blank)
	}
	padded := shmemsWithoutMSISwitch(`<domain><devices><shmem name=" extra "><msi>  </msi></shmem></devices></domain>`)
	if len(padded) != 1 || padded[0].Name != "extra" {
		t.Fatalf("padded msi = %+v", padded)
	}
	other := shmemsWithoutMSISwitch(`<domain><devices><shmem name="extra"><msi>yes</msi></shmem></devices></domain>`)
	if len(other) != 1 || other[0].Name != "extra" {
		t.Fatalf("non on/off msi = %+v", other)
	}
	unnamed := shmemsWithoutMSISwitch(`<domain><devices><shmem><msi>maybe</msi></shmem></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Name != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	mixed := shmemsWithoutMSISwitch(`<domain><devices><shmem name="ok"><msi ioeventfd="bad">on</msi></shmem><shmem name="bad"><msi ioeventfd="on">default</msi></shmem><shmem name="plain"><size unit="MiB">4</size></shmem></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Name != "bad" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if shmemsWithoutMSISwitch(`<domain><devices><shmem name="extra"><msi ioeventfd="bad" vectors="1"></msi></shmem></devices></domain>`) == nil {
		t.Fatal("attributes without on or off text were treated as the switch")
	}
	if shmemsWithoutMSISwitch(`<domain><devices><shmem name="extra"><server><msi>bad</msi></server></shmem></devices></domain>`) != nil {
		t.Fatal("nested msi was marked")
	}
	if shmemsWithoutMSISwitch(`<domain><devices><disk device="disk"><driver><msi>bad</msi></driver></disk></devices></domain>`) != nil {
		t.Fatal("disk was marked as shared memory")
	}
	if shmemsWithoutMSISwitch(`<domain><shmem name="extra"><msi>bad</msi></shmem></domain>`) != nil {
		t.Fatal("shmem outside devices was marked")
	}
	if shmemsWithoutMSISwitch("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if shmemsWithoutMSISwitch("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingShmemMSISwitch(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingShmemMSISwitches": []missingShmemMSISwitch{{Name: "doorbell"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingshmemmsiswitch", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明共享内存 MSI 开关", "on", "off", "不改共享内存", "data-tip", "没有写明共享内存 MSI 事件描述符", "doorbell", "未写名称"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"default", "maybe", "yes"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered an msi value via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingshmemmsiswitch", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些共享内存已有 msi") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "共享内存 MSI 开关已写成 on 或 off，没有 msi 元素，没有共享内存，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
