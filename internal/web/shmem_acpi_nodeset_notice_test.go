package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestShmemsWithoutACPINodeSet(t *testing.T) {
	if shmemsWithoutACPINodeSet(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without shared memory was marked")
	}
	if shmemsWithoutACPINodeSet(`<domain><devices><shmem name="extra"><size unit="MiB">4</size></shmem></devices></domain>`) != nil {
		t.Fatal("omitted acpi was marked")
	}
	if shmemsWithoutACPINodeSet(`<domain><devices><shmem name="extra"><acpi index="0"></acpi></shmem></devices></domain>`) != nil {
		t.Fatal("acpi without nodeset was marked")
	}
	for _, value := range []string{"0", "1", "0-3", "^2", "0-3,^2", " 0, 2 "} {
		if shmemsWithoutACPINodeSet(`<domain><devices><shmem name="extra"><acpi nodeset="`+value+`"></acpi></shmem></devices></domain>`) != nil {
			t.Fatalf("usable acpi nodeset %q was marked", value)
		}
	}
	blank := shmemsWithoutACPINodeSet(`<domain><devices><shmem name="doorbell"><acpi nodeset=""></acpi></shmem></devices></domain>`)
	if len(blank) != 1 || blank[0].Name != "doorbell" {
		t.Fatalf("blank acpi nodeset = %+v", blank)
	}
	padded := shmemsWithoutACPINodeSet(`<domain><devices><shmem name=" extra "><acpi nodeset="  "></acpi></shmem></devices></domain>`)
	if len(padded) != 1 || padded[0].Name != "extra" {
		t.Fatalf("padded acpi nodeset = %+v", padded)
	}
	word := shmemsWithoutACPINodeSet(`<domain><devices><shmem name="extra"><acpi nodeset="all"></acpi></shmem></devices></domain>`)
	if len(word) != 1 || word[0].Name != "extra" {
		t.Fatalf("word = %+v", word)
	}
	rangeOnly := shmemsWithoutACPINodeSet(`<domain><devices><shmem name="extra"><acpi nodeset="-"></acpi></shmem></devices></domain>`)
	if len(rangeOnly) != 1 || rangeOnly[0].Name != "extra" {
		t.Fatalf("range = %+v", rangeOnly)
	}
	unnamed := shmemsWithoutACPINodeSet(`<domain><devices><shmem><acpi nodeset=""></acpi></shmem></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Name != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	mixed := shmemsWithoutACPINodeSet(`<domain><devices><shmem name="ok"><acpi nodeset="0"></acpi></shmem><shmem name="bad"><acpi nodeset="no"></acpi></shmem><shmem name="plain"><acpi index="1"></acpi></shmem></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Name != "bad" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if shmemsWithoutACPINodeSet(`<domain><devices><shmem name="extra"><acpi index="0"></acpi></shmem></devices></domain>`) != nil {
		t.Fatal("acpi index was treated as a node set")
	}
	if shmemsWithoutACPINodeSet(`<domain><devices><shmem name="extra"><server><acpi nodeset=""></acpi></server></shmem></devices></domain>`) != nil {
		t.Fatal("nested nodeset was marked")
	}
	if shmemsWithoutACPINodeSet(`<domain><devices><memballoon model="virtio"><acpi nodeset=""></acpi></memballoon></devices></domain>`) != nil {
		t.Fatal("another device was marked as shared memory")
	}
	if shmemsWithoutACPINodeSet(`<domain><shmem name="extra"><acpi nodeset=""></acpi></shmem></domain>`) != nil {
		t.Fatal("shmem outside devices was marked")
	}
	if shmemsWithoutACPINodeSet("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if shmemsWithoutACPINodeSet("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingShmemACPINodeSet(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingShmemACPINodeSets": []missingShmemACPINodeSet{{Name: "doorbell"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingshmemacpinodeset", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明共享内存 ACPI 节点集", "acpi nodeset", "CPU 集合", "不改设备", "data-tip", "没有写明共享内存 ACPI 序号", "doorbell", "未写名称", "不显示节点集"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"nodeset=\"", "0-3", "^2"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a node set via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingshmemacpinodeset", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些共享内存已填写 acpi nodeset") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "共享内存 ACPI 节点集已是 CPU 集合，没有填写 nodeset，没有共享内存，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
