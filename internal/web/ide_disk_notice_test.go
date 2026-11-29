package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestIDEDiskControllersSkipVirtioAndOptical(t *testing.T) {
	xmlText := `<domain><devices>
		<disk type="file" device="disk"><target dev="vda" bus="virtio"/></disk>
		<disk type="file" device="disk"><target dev="sda" bus="sata"/></disk>
		<disk type="file" device="disk"><target dev="hda" bus="ide"/></disk>
		<disk type="file" device="cdrom"><target dev="hdb" bus="ide"/></disk>
		<disk type="file" device="disk"><target dev="hdd" bus="IDE"/></disk>
		<disk type="file" device="disk"><target dev="" bus="ide"/></disk>
	</devices></domain>`
	got := ideDiskControllers(xmlText)
	if len(got) != 2 || got[0].Target != "hda" || got[0].Bus != "ide" || got[1].Target != "hdd" {
		t.Fatalf("controllers = %+v", got)
	}
	if ideDiskControllers(`<domain><devices><disk device="disk"><target dev="vda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("a virtio disk was listed")
	}
	if ideDiskControllers("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if ideDiskControllers("  ") != nil {
		t.Fatal("blank XML was listed")
	}
}

func TestVMDetailRendersIDEDiskControllers(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"IDEControllers": []ideDiskController{{Target: "hda", Bus: "ide"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "idecontrollers", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"磁盘控制器仍是 IDE", "hda", "不改控制器", "中断和队列"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "idecontrollers", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "没有仍是 IDE 的磁盘控制器") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
