package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutTray(t *testing.T) {
	if disksWithoutTray(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a disk was marked")
	}
	missing := disksWithoutTray(`<domain><devices><disk type="file" device="disk"><source file="/images/data.qcow2"></source><target dev="vda"></target></disk></devices></domain>`)
	if len(missing) != 1 || missing[0].Target != "vda" || missing[0].Source != "/images/data.qcow2" {
		t.Fatal("disk without a tray was not marked")
	}
	blank := disksWithoutTray(`<domain><devices><disk device="cdrom"><source dev="/dev/sr0"></source><target dev="sda" tray="  "></target></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "sda" || blank[0].Source != "/dev/sr0" {
		t.Fatal("blank tray was not marked")
	}
	other := disksWithoutTray(`<domain><devices><disk device="floppy"><source name="pool/media"></source><target dev="fda" tray="ejected"></target></disk></devices></domain>`)
	if len(other) != 1 || other[0].Target != "fda" || other[0].Source != "pool/media" {
		t.Fatal("unknown tray was not marked")
	}
	for _, tray := range []string{"open", "closed", " Open ", "CLOSED"} {
		xmlText := `<domain><devices><disk device="cdrom"><target dev="sda" tray="` + tray + `"></target></disk></devices></domain>`
		if disksWithoutTray(xmlText) != nil {
			t.Fatalf("known tray %q was marked", tray)
		}
	}
	mixed := disksWithoutTray(`<domain><devices><disk device="cdrom"><target dev="sda" tray="open"></target></disk><disk device="disk"><source file="/images/data.qcow2"></source><target dev="vdb" removable="on"></target></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "vdb" || mixed[0].Source != "/images/data.qcow2" {
		t.Fatal("one unset tray among known trays was not marked")
	}
	if disksWithoutTray("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if disksWithoutTray("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskTray(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskTrays": []missingDiskTray{{Target: "sda", Source: "/dev/sr0"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisktray", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"磁盘没有写明托盘状态", "open", "closed", "不改磁盘", "data-tip", "没有写明可移动", "sda", "/dev/sr0", "未写目标", "光驱也参与"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisktray", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些磁盘没有把 tray") {
		t.Fatal("empty data rendered the missing notice")
	}
}
