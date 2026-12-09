package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestShmemsWithoutSizeUnit(t *testing.T) {
	if shmemsWithoutSizeUnit(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without shared memory was marked")
	}
	if shmemsWithoutSizeUnit(`<domain><devices><shmem name="extra"></shmem></devices></domain>`) {
		t.Fatal("omitted size was marked")
	}
	if !shmemsWithoutSizeUnit(`<domain><devices><shmem name="extra"><size>4</size></shmem></devices></domain>`) {
		t.Fatal("size without a unit was not marked")
	}
	if !shmemsWithoutSizeUnit(`<domain><devices><shmem name="extra"><size unit="">4</size></shmem></devices></domain>`) {
		t.Fatal("blank unit was not marked")
	}
	if !shmemsWithoutSizeUnit(`<domain><devices><shmem name="extra"><size unit="  ">4</size></shmem></devices></domain>`) {
		t.Fatal("padded blank unit was not marked")
	}
	if !shmemsWithoutSizeUnit(`<domain><devices><shmem name="extra"><size unit="pages">4</size></shmem></devices></domain>`) {
		t.Fatal("unknown unit was not marked")
	}
	for _, value := range []string{"b", "bytes", "KB", "K", "KiB", "MB", "M", "MiB", "GB", "G", "GiB", "TB", "T", "TiB", " mib "} {
		if shmemsWithoutSizeUnit(`<domain><devices><shmem name="extra"><size unit="` + value + `">4</size></shmem></devices></domain>`) {
			t.Fatalf("known unit %q was marked", value)
		}
	}
	if !shmemsWithoutSizeUnit(`<domain><devices><shmem name="ok"><size unit="MiB">4</size></shmem><shmem name="bad"><size unit="pages">1</size></shmem></devices></domain>`) {
		t.Fatal("a second region with an invalid unit was not marked")
	}
	if shmemsWithoutSizeUnit("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if shmemsWithoutSizeUnit("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingShmemSizeUnit(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingShmemSizeUnit": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingshmemsizeunit", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明共享内存大小单位", "unit", "KiB", "TiB", "不改内存", "data-tip", "没有写明共享内存大小"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingshmemsizeunit", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "大小单位已写明") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
