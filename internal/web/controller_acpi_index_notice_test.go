package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestControllersWithoutACPIIndex(t *testing.T) {
	if controllersWithoutACPIIndex(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a controller was marked")
	}
	if controllersWithoutACPIIndex(`<domain><devices><controller type="usb" index="0"></controller></devices></domain>`) != nil {
		t.Fatal("omitted acpi was marked")
	}
	if controllersWithoutACPIIndex(`<domain><devices><controller type="usb" index="0"><acpi></acpi></controller></devices></domain>`) != nil {
		t.Fatal("acpi without an index was marked")
	}
	if controllersWithoutACPIIndex(`<domain><devices><controller type="usb" index="0"><acpi nodeset="0"></acpi></controller></devices></domain>`) != nil {
		t.Fatal("acpi nodeset was treated as an index")
	}
	blank := controllersWithoutACPIIndex(`<domain><devices><controller type="usb" index="0"><acpi index=""></acpi></controller></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "usb" || blank[0].Index != "0" {
		t.Fatalf("blank index: %+v", blank)
	}
	spaces := controllersWithoutACPIIndex(`<domain><devices><controller type="scsi" index="1"><acpi index="   "></acpi></controller></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "scsi" || spaces[0].Index != "1" {
		t.Fatalf("whitespace index: %+v", spaces)
	}
	negative := controllersWithoutACPIIndex(`<domain><devices><controller type="pci" index="2"><acpi index="-1"></acpi></controller></devices></domain>`)
	if len(negative) != 1 || negative[0].Type != "pci" || negative[0].Index != "2" {
		t.Fatalf("negative index: %+v", negative)
	}
	word := controllersWithoutACPIIndex(`<domain><devices><controller type="virtio-serial" index="3"><acpi index="bad"></acpi></controller></devices></domain>`)
	if len(word) != 1 || word[0].Type != "virtio-serial" || word[0].Index != "3" {
		t.Fatalf("word index: %+v", word)
	}
	for _, value := range []string{"0", "7", " 12 "} {
		if controllersWithoutACPIIndex(`<domain><devices><controller type="usb" index="0"><acpi index="`+value+`"></acpi></controller></devices></domain>`) != nil {
			t.Fatalf("non-negative index %q was marked", value)
		}
	}
	unnamed := controllersWithoutACPIIndex(`<domain><devices><controller><acpi index=""></acpi></controller></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Type != "" || unnamed[0].Index != "" {
		t.Fatalf("unnamed: %+v", unnamed)
	}
	mixed := controllersWithoutACPIIndex(`<domain><devices><controller type="usb" index="0"><acpi index="1"></acpi></controller><controller type="usb" index="1"></controller><controller type="scsi" index="2"><acpi index="no"></acpi></controller></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "scsi" || mixed[0].Index != "2" {
		t.Fatalf("one invalid index among controllers: %+v", mixed)
	}
	if controllersWithoutACPIIndex(`<domain><devices><controller type="usb" index="bad"><acpi></acpi></controller></devices></domain>`) != nil {
		t.Fatal("controller index was treated as an acpi index")
	}
	if controllersWithoutACPIIndex(`<domain><devices><controller type="usb" index="0"><address type="usb" bus=""></address></controller></devices></domain>`) != nil {
		t.Fatal("address detail was treated as an acpi index")
	}
	if controllersWithoutACPIIndex(`<domain><devices><hub type="usb"><acpi index=""></acpi></hub></devices></domain>`) != nil {
		t.Fatal("hub acpi index was marked as a controller")
	}
	if controllersWithoutACPIIndex(`<domain><devices><controller type="usb" index="0"><acpi index="0"><acpi index=""></acpi></acpi></controller></devices></domain>`) != nil {
		t.Fatal("nested acpi was treated as the controller acpi index")
	}
	if controllersWithoutACPIIndex(`<domain><devices><disk device="disk"><acpi index=""></acpi></disk><controller type="usb" index="0"><acpi index="1"></acpi></controller></devices></domain>`) != nil {
		t.Fatal("disk acpi index was treated as the controller acpi index")
	}
	if controllersWithoutACPIIndex(`<domain><controller type="usb" index="0"><acpi index=""></acpi></controller></domain>`) != nil {
		t.Fatal("controller outside devices was marked")
	}
	if controllersWithoutACPIIndex("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if controllersWithoutACPIIndex("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingControllerACPIIndex(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingControllerACPIIndexes": []missingControllerACPIIndex{{Type: "usb", Index: "0"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrolleracpiindex", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明控制器 ACPI 序号", "acpi index", "非负整数", "不显示序号", "不改控制器", "data-tip", "没有写明控制器地址细节", "usb", "未写类型", "0"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, `index=""`) || strings.Contains(body, ">bad<") {
		t.Fatal("rendered notice showed an index")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrolleracpiindex", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些控制器已填写 acpi index") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "控制器 ACPI 序号已是非负整数，没有填写 index，没有控制器，或这台虚拟机的定义读不到。") {
		t.Fatalf("quiet state: %s", rendered.String())
	}
}
