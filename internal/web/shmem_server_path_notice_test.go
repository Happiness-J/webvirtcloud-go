package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestShmemsWithoutServerPath(t *testing.T) {
	if shmemsWithoutServerPath(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without shared memory was marked")
	}
	if shmemsWithoutServerPath(`<domain><devices><shmem name="extra"><size unit="MiB">4</size></shmem></devices></domain>`) != nil {
		t.Fatal("omitted server was marked")
	}
	if shmemsWithoutServerPath(`<domain><devices><shmem name="extra"><server></server></shmem></devices></domain>`) != nil {
		t.Fatal("omitted path was marked")
	}
	for _, value := range []string{"/tmp/ivshmem.sock", "/run/ivshmem/server.sock"} {
		if shmemsWithoutServerPath(`<domain><devices><shmem name="extra"><server path="`+value+`"></server></shmem></devices></domain>`) != nil {
			t.Fatalf("usable path %q was marked", value)
		}
	}
	blank := shmemsWithoutServerPath(`<domain><devices><shmem name="doorbell"><server path=""></server></shmem></devices></domain>`)
	if len(blank) != 1 || blank[0].Name != "doorbell" {
		t.Fatalf("blank path = %+v", blank)
	}
	padded := shmemsWithoutServerPath(`<domain><devices><shmem name=" extra "><server path="  "></server></shmem></devices></domain>`)
	if len(padded) != 1 || padded[0].Name != "extra" {
		t.Fatalf("padded path = %+v", padded)
	}
	relative := shmemsWithoutServerPath(`<domain><devices><shmem name="extra"><server path="ivshmem.sock"></server></shmem></devices></domain>`)
	if len(relative) != 1 || relative[0].Name != "extra" {
		t.Fatalf("relative path = %+v", relative)
	}
	spaced := shmemsWithoutServerPath(`<domain><devices><shmem name="extra"><server path=" /tmp/ivshmem.sock "></server></shmem></devices></domain>`)
	if len(spaced) != 1 || spaced[0].Name != "extra" {
		t.Fatalf("padded absolute path = %+v", spaced)
	}
	unnamed := shmemsWithoutServerPath(`<domain><devices><shmem><server path="relative"></server></shmem></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Name != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	mixed := shmemsWithoutServerPath(`<domain><devices><shmem name="ok"><server path="/tmp/ok.sock"></server></shmem><shmem name="bad"><server path="bad.sock"></server></shmem><shmem name="plain"><size unit="MiB">4</size></shmem></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Name != "bad" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if shmemsWithoutServerPath(`<domain><devices><shmem name="extra"><size unit="MiB">4</size></shmem></devices></domain>`) != nil {
		t.Fatal("name or size was treated as a server path")
	}
	if shmemsWithoutServerPath(`<domain><devices><shmem name="extra"><server><path></path></server></shmem></devices></domain>`) != nil {
		t.Fatal("path element was marked")
	}
	if shmemsWithoutServerPath(`<domain><devices><shmem name="extra"><msi><server path="bad"></server></msi></shmem></devices></domain>`) != nil {
		t.Fatal("nested server path was marked")
	}
	if shmemsWithoutServerPath(`<domain><devices><disk device="disk"><source path="bad"></source></disk></devices></domain>`) != nil {
		t.Fatal("another device was marked as shared memory")
	}
	if shmemsWithoutServerPath(`<domain><shmem name="extra"><server path="bad"></server></shmem></domain>`) != nil {
		t.Fatal("shmem outside devices was marked")
	}
	if shmemsWithoutServerPath("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if shmemsWithoutServerPath("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingShmemServerPath(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingShmemServerPaths": []missingShmemServerPath{{Name: "doorbell"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingshmemserverpath", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明共享内存服务路径", "server path", "不改共享内存", "不显示路径", "data-tip", "没有写明共享内存名称", "doorbell", "未写名称", "绝对路径"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"/tmp/ivshmem.sock", "ivshmem.sock", "path=\"bad\""} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a path via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingshmemserverpath", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些共享内存已填写 server path") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "共享内存服务路径已是绝对路径，没有填写 path，没有共享内存，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
