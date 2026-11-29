package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestIDEOpticalDrivesSkipDataDisksAndOtherBuses(t *testing.T) {
	xmlText := `<domain><devices>
		<disk type="file" device="disk"><target dev="vda" bus="virtio"/></disk>
		<disk type="file" device="disk"><target dev="hda" bus="ide"/></disk>
		<disk type="file" device="cdrom"><target dev="sda" bus="sata"/></disk>
		<disk type="file" device="cdrom"><target dev="hdb" bus="ide"/></disk>
		<disk type="file" device="CDROM"><target dev="hdc" bus="IDE"/></disk>
		<disk type="file" device="cdrom"><target dev="" bus="ide"/></disk>
		<disk type="file" device="cdrom"><target dev="hdd"/></disk>
	</devices></domain>`
	got := ideOpticalDrives(xmlText)
	if len(got) != 2 || got[0].Target != "hdb" || got[0].Bus != "ide" || got[1].Target != "hdc" || got[1].Bus != "ide" {
		t.Fatalf("drives = %+v", got)
	}
	if ideOpticalDrives(`<domain><devices><disk device="cdrom"><target dev="sda" bus="sata"/></disk></devices></domain>`) != nil {
		t.Fatal("a sata optical drive was listed")
	}
	if ideOpticalDrives("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if ideOpticalDrives("  ") != nil {
		t.Fatal("blank XML was listed")
	}
}

func TestVMDetailRendersIDEOpticalDrives(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"IDEOptical": []ideOpticalDrive{{Target: "hdb", Bus: "ide"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "idecdrom", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"光驱仍是老式 IDE", "hdb", "不改总线", "不弹出"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "idecdrom", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "没有仍是 IDE 的光驱") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
