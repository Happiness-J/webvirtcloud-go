package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestShmemsWithoutMSIIOEventFD(t *testing.T) {
	if shmemsWithoutMSIIOEventFD(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without shared memory was marked")
	}
	if shmemsWithoutMSIIOEventFD(`<domain><devices><shmem name="extra"><size unit="MiB">4</size></shmem></devices></domain>`) != nil {
		t.Fatal("omitted msi was marked")
	}
	if shmemsWithoutMSIIOEventFD(`<domain><devices><shmem name="extra"><msi vectors="1"></msi></shmem></devices></domain>`) != nil {
		t.Fatal("omitted ioeventfd was marked")
	}
	for _, value := range []string{"on", "off", "ON", " Off "} {
		if shmemsWithoutMSIIOEventFD(`<domain><devices><shmem name="extra"><msi ioeventfd="`+value+`"></msi></shmem></devices></domain>`) != nil {
			t.Fatalf("usable ioeventfd %q was marked", value)
		}
	}
	blank := shmemsWithoutMSIIOEventFD(`<domain><devices><shmem name="doorbell"><msi ioeventfd=""></msi></shmem></devices></domain>`)
	if len(blank) != 1 || blank[0].Name != "doorbell" {
		t.Fatalf("blank ioeventfd = %+v", blank)
	}
	padded := shmemsWithoutMSIIOEventFD(`<domain><devices><shmem name=" extra "><msi ioeventfd="  "></msi></shmem></devices></domain>`)
	if len(padded) != 1 || padded[0].Name != "extra" {
		t.Fatalf("padded ioeventfd = %+v", padded)
	}
	other := shmemsWithoutMSIIOEventFD(`<domain><devices><shmem name="extra"><msi ioeventfd="yes"></msi></shmem></devices></domain>`)
	if len(other) != 1 || other[0].Name != "extra" {
		t.Fatalf("non on/off ioeventfd = %+v", other)
	}
	unnamed := shmemsWithoutMSIIOEventFD(`<domain><devices><shmem><msi ioeventfd="maybe"></msi></shmem></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Name != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	mixed := shmemsWithoutMSIIOEventFD(`<domain><devices><shmem name="ok"><msi ioeventfd="on" vectors="1"></msi></shmem><shmem name="bad"><msi ioeventfd="default"></msi></shmem><shmem name="plain"><size unit="MiB">4</size></shmem></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Name != "bad" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if shmemsWithoutMSIIOEventFD(`<domain><devices><shmem name="extra"><size unit="MiB">4</size></shmem></devices></domain>`) != nil {
		t.Fatal("size was treated as an MSI switch")
	}
	if shmemsWithoutMSIIOEventFD(`<domain><devices><shmem name="extra"><server><msi ioeventfd="bad"></msi></server></shmem></devices></domain>`) != nil {
		t.Fatal("nested ioeventfd was marked")
	}
	if shmemsWithoutMSIIOEventFD(`<domain><devices><disk device="disk"><driver ioeventfd="bad"></driver></disk></devices></domain>`) != nil {
		t.Fatal("disk was marked as shared memory")
	}
	if shmemsWithoutMSIIOEventFD(`<domain><shmem name="extra"><msi ioeventfd="bad"></msi></shmem></domain>`) != nil {
		t.Fatal("shmem outside devices was marked")
	}
	if shmemsWithoutMSIIOEventFD("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if shmemsWithoutMSIIOEventFD("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingShmemMSIIOEventFD(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingShmemMSIIOEventFDs": []missingShmemMSIIOEventFD{{Name: "doorbell"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingshmemmsiioeventfd", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明共享内存 MSI 事件描述符", "ioeventfd", "不改共享内存", "data-tip", "没有写明共享内存大小", "doorbell", "未写名称"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"default", "maybe", "ioeventfd=\"bad\""} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered an ioeventfd value via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingshmemmsiioeventfd", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些共享内存已填写 msi ioeventfd") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "共享内存 MSI 事件描述符已填写，没有填写 ioeventfd，没有共享内存，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
