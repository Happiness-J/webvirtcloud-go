package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestSoundsWithoutACPIIndex(t *testing.T) {
	if soundsWithoutACPIIndex(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a sound device was marked")
	}
	if soundsWithoutACPIIndex(`<domain><devices><sound model="ich9"><address type="pci"></address></sound></devices></domain>`) != nil {
		t.Fatal("omitted acpi index was marked")
	}
	if soundsWithoutACPIIndex(`<domain><devices><sound model="ich9"><acpi></acpi></sound></devices></domain>`) != nil {
		t.Fatal("acpi without index was marked")
	}
	for _, value := range []string{"0", "1", "12"} {
		if soundsWithoutACPIIndex(`<domain><devices><sound model="ich9"><acpi index="`+value+`"></acpi></sound></devices></domain>`) != nil {
			t.Fatalf("usable acpi index %q was marked", value)
		}
	}
	blank := soundsWithoutACPIIndex(`<domain><devices><sound model="ich9"><acpi index=""></acpi></sound></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "ich9" {
		t.Fatalf("blank acpi index = %+v", blank)
	}
	if soundsWithoutACPIIndex(`<domain><devices><sound model="ich9"><acpi index=" 2 "></acpi></sound></devices></domain>`) != nil {
		t.Fatal("trimmed acpi index was marked")
	}
	spaces := soundsWithoutACPIIndex(`<domain><devices><sound model="ac97"><acpi index="  "></acpi></sound></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "ac97" {
		t.Fatalf("spaces = %+v", spaces)
	}
	plus := soundsWithoutACPIIndex(`<domain><devices><sound model="ich9"><acpi index="+1"></acpi></sound></devices></domain>`)
	if len(plus) != 1 || plus[0].Model != "ich9" {
		t.Fatalf("plus = %+v", plus)
	}
	negative := soundsWithoutACPIIndex(`<domain><devices><sound model="ich9"><acpi index="-1"></acpi></sound></devices></domain>`)
	if len(negative) != 1 || negative[0].Model != "ich9" {
		t.Fatalf("negative = %+v", negative)
	}
	fraction := soundsWithoutACPIIndex(`<domain><devices><sound model="ich9"><acpi index="1.5"></acpi></sound></devices></domain>`)
	if len(fraction) != 1 || fraction[0].Model != "ich9" {
		t.Fatalf("fraction = %+v", fraction)
	}
	unnamed := soundsWithoutACPIIndex(`<domain><devices><sound><acpi index=""></acpi></sound></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed sound = %+v", unnamed)
	}
	mixed := soundsWithoutACPIIndex(`<domain><devices><sound model="ich9"><acpi index="0"></acpi></sound><sound model="ac97"><acpi index=""></acpi></sound><sound model="virtio"></sound></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "ac97" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if soundsWithoutACPIIndex(`<domain><devices><sound model="ich9"><alias name="sound0"></alias></sound></devices></domain>`) != nil {
		t.Fatal("model or alias was treated as an acpi index")
	}
	if soundsWithoutACPIIndex(`<domain><devices><sound model="ich9"><codec type="duplex"><acpi index=""></acpi></codec></sound></devices></domain>`) != nil {
		t.Fatal("nested index was treated as the sound acpi index")
	}
	if soundsWithoutACPIIndex(`<domain><devices><memballoon model="virtio"><acpi index=""></acpi></memballoon></devices></domain>`) != nil {
		t.Fatal("balloon was marked as a sound device")
	}
	if soundsWithoutACPIIndex(`<domain><sound model="ich9"><acpi index=""></acpi></sound></domain>`) != nil {
		t.Fatal("sound outside devices was marked")
	}
	if soundsWithoutACPIIndex("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if soundsWithoutACPIIndex("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingSoundACPIIndex(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingSoundACPIIndexes": []missingSoundACPIIndex{{Model: "ich9"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsoundacpiindex", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明声卡 ACPI 序号", "acpi index", "非负整数", "不改声卡", "data-tip", "没有写明声卡型号", "ich9", "未写型号"} {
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
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsoundacpiindex", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些声卡已填写 acpi index") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "声卡 ACPI 序号已是非负整数，没有填写 index，没有声卡，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
