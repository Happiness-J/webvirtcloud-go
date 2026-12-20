package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestBalloonsWithoutACPIIndex(t *testing.T) {
	if balloonsWithoutACPIIndex(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory balloon was marked")
	}
	if balloonsWithoutACPIIndex(`<domain><devices><memballoon model="virtio"><address type="pci"></address></memballoon></devices></domain>`) != nil {
		t.Fatal("omitted acpi index was marked")
	}
	if balloonsWithoutACPIIndex(`<domain><devices><memballoon model="virtio"><acpi></acpi></memballoon></devices></domain>`) != nil {
		t.Fatal("acpi without index was marked")
	}
	for _, value := range []string{"0", "1", "12"} {
		if balloonsWithoutACPIIndex(`<domain><devices><memballoon model="virtio"><acpi index="`+value+`"></acpi></memballoon></devices></domain>`) != nil {
			t.Fatalf("usable acpi index %q was marked", value)
		}
	}
	blank := balloonsWithoutACPIIndex(`<domain><devices><memballoon model="virtio"><acpi index=""></acpi></memballoon></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "virtio" {
		t.Fatalf("blank acpi index = %+v", blank)
	}
	if balloonsWithoutACPIIndex(`<domain><devices><memballoon model="virtio"><acpi index=" 2 "></acpi></memballoon></devices></domain>`) != nil {
		t.Fatal("trimmed acpi index was marked")
	}
	spaces := balloonsWithoutACPIIndex(`<domain><devices><memballoon model="xen"><acpi index="  "></acpi></memballoon></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "xen" {
		t.Fatalf("spaces = %+v", spaces)
	}
	plus := balloonsWithoutACPIIndex(`<domain><devices><memballoon model="virtio"><acpi index="+1"></acpi></memballoon></devices></domain>`)
	if len(plus) != 1 || plus[0].Model != "virtio" {
		t.Fatalf("plus = %+v", plus)
	}
	negative := balloonsWithoutACPIIndex(`<domain><devices><memballoon model="virtio"><acpi index="-1"></acpi></memballoon></devices></domain>`)
	if len(negative) != 1 || negative[0].Model != "virtio" {
		t.Fatalf("negative = %+v", negative)
	}
	fraction := balloonsWithoutACPIIndex(`<domain><devices><memballoon model="virtio"><acpi index="1.5"></acpi></memballoon></devices></domain>`)
	if len(fraction) != 1 || fraction[0].Model != "virtio" {
		t.Fatalf("fraction = %+v", fraction)
	}
	unnamed := balloonsWithoutACPIIndex(`<domain><devices><memballoon><acpi index=""></acpi></memballoon></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed balloon = %+v", unnamed)
	}
	mixed := balloonsWithoutACPIIndex(`<domain><devices><memballoon model="virtio"><acpi index="0"></acpi></memballoon><memballoon model="xen"><acpi index=""></acpi></memballoon><memballoon model="none"></memballoon></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "xen" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if balloonsWithoutACPIIndex(`<domain><devices><memballoon model="virtio"><alias name="balloon0"></alias></memballoon></devices></domain>`) != nil {
		t.Fatal("model or alias was treated as an acpi index")
	}
	if balloonsWithoutACPIIndex(`<domain><devices><memballoon model="virtio"><stats period="10"><acpi index=""></acpi></stats></memballoon></devices></domain>`) != nil {
		t.Fatal("nested index was treated as the balloon acpi index")
	}
	if balloonsWithoutACPIIndex(`<domain><devices><vsock model="virtio"><acpi index=""></acpi></vsock></devices></domain>`) != nil {
		t.Fatal("vsock was marked as a balloon")
	}
	if balloonsWithoutACPIIndex(`<domain><memballoon model="virtio"><acpi index=""></acpi></memballoon></domain>`) != nil {
		t.Fatal("balloon outside devices was marked")
	}
	if balloonsWithoutACPIIndex("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if balloonsWithoutACPIIndex("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingBalloonACPIIndex(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingBalloonACPIIndexes": []missingBalloonACPIIndex{{Model: "virtio"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingballoonacpiindex", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存气球 ACPI 序号", "acpi index", "非负整数", "不改气球", "data-tip", "没有写明内存气球型号", "virtio", "未写型号", "不显示序号"} {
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
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingballoonacpiindex", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些内存气球已填写 acpi index") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "内存气球 ACPI 序号已是非负整数，没有填写 index，没有内存气球元素，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
