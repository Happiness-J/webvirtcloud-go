package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestPstoresWithoutSizeUnit(t *testing.T) {
	if pstoresWithoutSizeUnit(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a pstore was marked")
	}
	if pstoresWithoutSizeUnit(`<domain><devices><pstore></pstore></devices></domain>`) {
		t.Fatal("pstore without size was marked")
	}
	if pstoresWithoutSizeUnit(`<domain><devices><pstore><size>1048576</size></pstore></devices></domain>`) {
		t.Fatal("omitted unit was marked")
	}
	if pstoresWithoutSizeUnit(`<domain><devices><shmem name="extra"><size unit="pages">4</size></shmem></devices></domain>`) {
		t.Fatal("shared-memory size unit was treated as the pstore unit")
	}
	if !pstoresWithoutSizeUnit(`<domain><devices><pstore><size unit="">1048576</size></pstore></devices></domain>`) {
		t.Fatal("blank unit was not marked")
	}
	if !pstoresWithoutSizeUnit(`<domain><devices><pstore><size unit="  ">1048576</size></pstore></devices></domain>`) {
		t.Fatal("padded unit was not marked")
	}
	for _, value := range []string{"pages", "byte", "kibibytes", "Mi", "0"} {
		if !pstoresWithoutSizeUnit(`<domain><devices><pstore><size unit="` + value + `">1048576</size></pstore></devices></domain>`) {
			t.Fatalf("unknown unit %q was not marked", value)
		}
	}
	for _, value := range []string{"b", "bytes", "KB", "K", "KiB", "MB", "M", "MiB", "GB", "G", "GiB", "TB", "T", "TiB", "PB", "P", "PiB", "EB", "E", "EiB", " mib "} {
		if pstoresWithoutSizeUnit(`<domain><devices><pstore><size unit="` + value + `">1048576</size></pstore></devices></domain>`) {
			t.Fatalf("known unit %q was marked", value)
		}
	}
	if !pstoresWithoutSizeUnit(`<domain><devices><pstore><size unit="KiB">1024</size></pstore><pstore><size unit="pages">1</size></pstore></devices></domain>`) {
		t.Fatal("mixed stores were not marked")
	}
	if pstoresWithoutSizeUnit(`<domain><devices><memory model="nvdimm"><target><size unit="pages">4</size></target></memory></devices></domain>`) {
		t.Fatal("memory device size unit was treated as the pstore unit")
	}
	if pstoresWithoutSizeUnit(`<domain><devices><pstore unit="pages"><size>1048576</size></pstore></devices></domain>`) {
		t.Fatal("device unit was marked")
	}
	if pstoresWithoutSizeUnit(`<domain><devices><pstore><path><size unit="pages">1048576</size></path></pstore></devices></domain>`) {
		t.Fatal("nested size unit was marked")
	}
	if pstoresWithoutSizeUnit(`<domain><devices><disk device="disk"><source><size unit="pages">1048576</size></source></disk></devices></domain>`) {
		t.Fatal("disk was marked as a pstore")
	}
	if pstoresWithoutSizeUnit(`<domain><pstore><size unit="pages">1048576</size></pstore></domain>`) {
		t.Fatal("pstore outside devices was marked")
	}
	if pstoresWithoutSizeUnit("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if pstoresWithoutSizeUnit("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingPstoreSizeUnit(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingPstoreSizeUnit": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingpstoresizeunit", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明持久存储大小单位", "unit", "KiB", "EiB", "不改持久存储", "data-tip", "没有写明共享内存大小单位"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"kibibytes", "1048576", `unit=""`} {
		if strings.Contains(body, secret) {
			t.Fatalf("notice leaked %s", secret)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingpstoresizeunit", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有 pstore，但没有把 size") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "持久存储大小单位已写成已知容量单位，没有填写 unit，没有持久存储，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
