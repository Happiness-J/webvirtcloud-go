package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestBlankCacheOpticalDrivesSkipDataDisksAndExplicitCache(t *testing.T) {
	xmlText := `<domain><devices>
		<disk type="file" device="disk"><driver name="qemu" type="qcow2"/><target dev="vda"/></disk>
		<disk type="file" device="cdrom"><driver name="qemu" cache="none"/><target dev="sda"/></disk>
		<disk type="file" device="cdrom"><driver name="qemu"/><target dev="hdb"/></disk>
		<disk type="file" device="CDROM"><driver cache=" "/><target dev="hdc"/></disk>
		<disk type="file" device="cdrom"><target dev="hdd"/></disk>
		<disk type="file" device="cdrom"><driver cache="writethrough"/><target dev="sdb"/></disk>
		<disk type="file" device="cdrom"><driver name="qemu"/><target dev=""/></disk>
	</devices></domain>`
	got := blankCacheOpticalDrives(xmlText)
	if len(got) != 3 || got[0].Target != "hdb" || got[1].Target != "hdc" || got[2].Target != "hdd" {
		t.Fatalf("drives = %+v", got)
	}
	if blankCacheOpticalDrives(`<domain><devices><disk device="cdrom"><driver cache="none"/><target dev="sda"/></disk></devices></domain>`) != nil {
		t.Fatal("an explicit cache was listed")
	}
	if blankCacheOpticalDrives(`<domain><devices><disk device="disk"><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("a data disk was listed")
	}
	if blankCacheOpticalDrives("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if blankCacheOpticalDrives("  ") != nil {
		t.Fatal("blank XML was listed")
	}
}

func TestVMDetailRendersBlankCacheOpticalDrives(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"BlankCDROMCache": []blankCacheOptical{{Target: "hdb"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankcdromcache", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"光驱缓存没有写明", "hdb", "不改缓存", "不弹出"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankcdromcache", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "没有缓存模式留空的光驱") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
