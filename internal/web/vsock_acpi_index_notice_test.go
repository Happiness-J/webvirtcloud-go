package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVSocksWithoutACPIIndex(t *testing.T) {
	if vsocksWithoutACPIIndex(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a vsock was marked")
	}
	if vsocksWithoutACPIIndex(`<domain><devices><vsock model="virtio"><cid address="3"></cid></vsock></devices></domain>`) != nil {
		t.Fatal("omitted acpi was marked")
	}
	if vsocksWithoutACPIIndex(`<domain><devices><vsock model="virtio"><acpi></acpi></vsock></devices></domain>`) != nil {
		t.Fatal("omitted index was marked")
	}
	for _, value := range []string{"0", "1", "128"} {
		if vsocksWithoutACPIIndex(`<domain><devices><vsock model="virtio"><acpi index="`+value+`"></acpi></vsock></devices></domain>`) != nil {
			t.Fatalf("usable acpi index %q was marked", value)
		}
	}
	blank := vsocksWithoutACPIIndex(`<domain><devices><vsock model="virtio"><acpi index=""></acpi></vsock></devices></domain>`)
	if len(blank) != 1 {
		t.Fatalf("blank index = %+v", blank)
	}
	if vsocksWithoutACPIIndex(`<domain><devices><vsock model="virtio"><acpi index=" 2 "></acpi></vsock></devices></domain>`) != nil {
		t.Fatal("trimmed acpi index was marked")
	}
	spaces := vsocksWithoutACPIIndex(`<domain><devices><vsock model="virtio"><acpi index="  "></acpi></vsock></devices></domain>`)
	if len(spaces) != 1 {
		t.Fatalf("space-only index = %+v", spaces)
	}
	plus := vsocksWithoutACPIIndex(`<domain><devices><vsock model="virtio"><acpi index="+1"></acpi></vsock></devices></domain>`)
	if len(plus) != 1 {
		t.Fatalf("signed index = %+v", plus)
	}
	negative := vsocksWithoutACPIIndex(`<domain><devices><vsock model="virtio"><acpi index="-1"></acpi></vsock></devices></domain>`)
	if len(negative) != 1 {
		t.Fatalf("negative index = %+v", negative)
	}
	fraction := vsocksWithoutACPIIndex(`<domain><devices><vsock model="virtio"><acpi index="1.5"></acpi></vsock></devices></domain>`)
	if len(fraction) != 1 {
		t.Fatalf("fraction index = %+v", fraction)
	}
	mixed := vsocksWithoutACPIIndex(`<domain><devices><vsock model="virtio"><acpi index="0"></acpi></vsock><vsock model="virtio"><acpi index=""></acpi></vsock><vsock model="virtio"></vsock></devices></domain>`)
	if len(mixed) != 1 {
		t.Fatalf("mixed = %+v", mixed)
	}
	if vsocksWithoutACPIIndex(`<domain><devices><vsock model="other"><cid address="3"></cid></vsock></devices></domain>`) != nil {
		t.Fatal("model was treated as an acpi index")
	}
	if vsocksWithoutACPIIndex(`<domain><devices><vsock model="virtio"><cid><acpi index=""></acpi></cid></vsock></devices></domain>`) != nil {
		t.Fatal("nested index was treated as the device index")
	}
	if vsocksWithoutACPIIndex(`<domain><devices><channel type="unix"><acpi index=""></acpi><target type="virtio" name="org.qemu.guest_agent.0"/></channel></devices></domain>`) != nil {
		t.Fatal("channel was marked as a vsock")
	}
	if vsocksWithoutACPIIndex(`<domain><vsock model="virtio"><acpi index=""></acpi></vsock></domain>`) != nil {
		t.Fatal("vsock outside devices was marked")
	}
	if vsocksWithoutACPIIndex("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if vsocksWithoutACPIIndex("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingVsockACPIIndex(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingVsockACPIIndexes": []missingVsockACPIIndex{{}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvsockacpiindex", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明客户机套接字 ACPI 序号", "acpi index", "不改设备", "data-tip", "没有写明客户机套接字型号", "未写可用 ACPI 序号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvsockacpiindex", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些客户机套接字已填写 acpi index") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "客户机套接字 ACPI 序号已是非负整数，没有填写 index，没有 vsock，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
