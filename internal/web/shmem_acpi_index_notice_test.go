package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestShmemsWithoutACPIIndex(t *testing.T) {
	if shmemsWithoutACPIIndex(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without shared memory was marked")
	}
	if shmemsWithoutACPIIndex(`<domain><devices><shmem name="extra"><size unit="MiB">4</size></shmem></devices></domain>`) != nil {
		t.Fatal("omitted acpi was marked")
	}
	if shmemsWithoutACPIIndex(`<domain><devices><shmem name="extra"><acpi></acpi></shmem></devices></domain>`) != nil {
		t.Fatal("acpi without index was marked")
	}
	for _, value := range []string{"0", "1", "12", " 32 "} {
		if shmemsWithoutACPIIndex(`<domain><devices><shmem name="extra"><acpi index="`+value+`"></acpi></shmem></devices></domain>`) != nil {
			t.Fatalf("usable acpi index %q was marked", value)
		}
	}
	blank := shmemsWithoutACPIIndex(`<domain><devices><shmem name="doorbell"><acpi index=""></acpi></shmem></devices></domain>`)
	if len(blank) != 1 || blank[0].Name != "doorbell" {
		t.Fatalf("blank acpi index = %+v", blank)
	}
	padded := shmemsWithoutACPIIndex(`<domain><devices><shmem name=" extra "><acpi index="  "></acpi></shmem></devices></domain>`)
	if len(padded) != 1 || padded[0].Name != "extra" {
		t.Fatalf("padded acpi index = %+v", padded)
	}
	plus := shmemsWithoutACPIIndex(`<domain><devices><shmem name="extra"><acpi index="+1"></acpi></shmem></devices></domain>`)
	if len(plus) != 1 || plus[0].Name != "extra" {
		t.Fatalf("plus = %+v", plus)
	}
	negative := shmemsWithoutACPIIndex(`<domain><devices><shmem name="extra"><acpi index="-1"></acpi></shmem></devices></domain>`)
	if len(negative) != 1 || negative[0].Name != "extra" {
		t.Fatalf("negative = %+v", negative)
	}
	fraction := shmemsWithoutACPIIndex(`<domain><devices><shmem name="extra"><acpi index="1.5"></acpi></shmem></devices></domain>`)
	if len(fraction) != 1 || fraction[0].Name != "extra" {
		t.Fatalf("fraction = %+v", fraction)
	}
	unnamed := shmemsWithoutACPIIndex(`<domain><devices><shmem><acpi index=""></acpi></shmem></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Name != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	mixed := shmemsWithoutACPIIndex(`<domain><devices><shmem name="ok"><acpi index="0"></acpi></shmem><shmem name="bad"><acpi index="no"></acpi></shmem><shmem name="plain"><alias name="shmem0"></alias></shmem></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Name != "bad" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if shmemsWithoutACPIIndex(`<domain><devices><shmem name="extra"><alias name="shmem0"></alias></shmem></devices></domain>`) != nil {
		t.Fatal("alias was treated as an acpi index")
	}
	if shmemsWithoutACPIIndex(`<domain><devices><shmem name="extra"><server><acpi index=""></acpi></server></shmem></devices></domain>`) != nil {
		t.Fatal("nested index was marked")
	}
	if shmemsWithoutACPIIndex(`<domain><devices><memballoon model="virtio"><acpi index=""></acpi></memballoon></devices></domain>`) != nil {
		t.Fatal("another device was marked as shared memory")
	}
	if shmemsWithoutACPIIndex(`<domain><shmem name="extra"><acpi index=""></acpi></shmem></domain>`) != nil {
		t.Fatal("shmem outside devices was marked")
	}
	if shmemsWithoutACPIIndex("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if shmemsWithoutACPIIndex("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingShmemACPIIndex(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingShmemACPIIndexes": []missingShmemACPIIndex{{Name: "doorbell"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingshmemacpiindex", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明共享内存 ACPI 序号", "acpi index", "非负整数", "不改设备", "data-tip", "没有写明共享内存名称", "doorbell", "未写名称", "不显示序号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"index=\"", "-1", "1.5"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered an index via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingshmemacpiindex", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些共享内存已填写 acpi index") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "共享内存 ACPI 序号已是非负整数，没有填写 index，没有共享内存，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
