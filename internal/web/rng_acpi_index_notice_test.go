package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRNGsWithoutACPIIndex(t *testing.T) {
	if rngsWithoutACPIIndex(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an rng was marked")
	}
	if rngsWithoutACPIIndex(`<domain><devices><rng model="virtio"><backend model="random"></backend></rng></devices></domain>`) != nil {
		t.Fatal("omitted acpi was marked")
	}
	if rngsWithoutACPIIndex(`<domain><devices><rng model="virtio"><acpi></acpi></rng></devices></domain>`) != nil {
		t.Fatal("acpi without index was marked")
	}
	for _, value := range []string{"0", "1", "12", " 32 "} {
		if rngsWithoutACPIIndex(`<domain><devices><rng model="virtio"><acpi index="`+value+`"></acpi></rng></devices></domain>`) != nil {
			t.Fatalf("usable acpi index %q was marked", value)
		}
	}
	blank := rngsWithoutACPIIndex(`<domain><devices><rng model="virtio"><acpi index=""></acpi></rng></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "virtio" {
		t.Fatalf("blank acpi index = %+v", blank)
	}
	padded := rngsWithoutACPIIndex(`<domain><devices><rng model=" virtio "><acpi index="  "></acpi></rng></devices></domain>`)
	if len(padded) != 1 || padded[0].Model != "virtio" {
		t.Fatalf("padded acpi index = %+v", padded)
	}
	plus := rngsWithoutACPIIndex(`<domain><devices><rng model="virtio"><acpi index="+1"></acpi></rng></devices></domain>`)
	if len(plus) != 1 || plus[0].Model != "virtio" {
		t.Fatalf("plus = %+v", plus)
	}
	negative := rngsWithoutACPIIndex(`<domain><devices><rng model="virtio"><acpi index="-1"></acpi></rng></devices></domain>`)
	if len(negative) != 1 || negative[0].Model != "virtio" {
		t.Fatalf("negative = %+v", negative)
	}
	fraction := rngsWithoutACPIIndex(`<domain><devices><rng model="virtio"><acpi index="1.5"></acpi></rng></devices></domain>`)
	if len(fraction) != 1 || fraction[0].Model != "virtio" {
		t.Fatalf("fraction = %+v", fraction)
	}
	unnamed := rngsWithoutACPIIndex(`<domain><devices><rng><acpi index=""></acpi></rng></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	mixed := rngsWithoutACPIIndex(`<domain><devices><rng model="virtio"><acpi index="0"></acpi></rng><rng model="virtio-non-transitional"><acpi index="no"></acpi></rng><rng model="virtio"><alias name="rng0"></alias></rng></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "virtio-non-transitional" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if rngsWithoutACPIIndex(`<domain><devices><rng model="virtio"><alias name="rng0"></alias></rng></devices></domain>`) != nil {
		t.Fatal("alias was treated as an acpi index")
	}
	if rngsWithoutACPIIndex(`<domain><devices><rng model="virtio"><backend model="random"><acpi index=""></acpi></backend></rng></devices></domain>`) != nil {
		t.Fatal("nested index was marked")
	}
	if rngsWithoutACPIIndex(`<domain><devices><shmem name="extra"><acpi index=""></acpi></shmem></devices></domain>`) != nil {
		t.Fatal("another device was marked as an rng")
	}
	if rngsWithoutACPIIndex(`<domain><rng model="virtio"><acpi index=""></acpi></rng></domain>`) != nil {
		t.Fatal("rng outside devices was marked")
	}
	if rngsWithoutACPIIndex("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if rngsWithoutACPIIndex("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingRNGACPIIndex(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRNGACPIIndexes": []missingRNGACPIIndex{{Model: "virtio"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingrngacpiindex", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明随机数设备 ACPI 序号", "acpi index", "非负整数", "不改设备", "data-tip", "没有写明随机数设备型号", "virtio", "未写型号", "不显示序号"} {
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
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingrngacpiindex", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些随机数设备已填写 acpi index") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "随机数设备 ACPI 序号已是非负整数，没有填写 index，没有随机数设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
