package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutReservation(t *testing.T) {
	if disksWithoutReservation(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a disk was marked")
	}
	missing := disksWithoutReservation(`<domain><devices><disk type="block" device="disk"><source dev="/dev/sdb"></source><target dev="sdb"></target></disk></devices></domain>`)
	if len(missing) != 1 || missing[0].Target != "sdb" || missing[0].Source != "/dev/sdb" {
		t.Fatal("data disk without a reservation was not marked")
	}
	empty := disksWithoutReservation(`<domain><devices><disk device="lun"><source file="/images/shared.raw"><reservations></reservations></source><target dev="sdc"></target></disk></devices></domain>`)
	if len(empty) != 1 || empty[0].Target != "sdc" || empty[0].Source != "/images/shared.raw" {
		t.Fatal("empty reservations element was not marked")
	}
	blank := disksWithoutReservation(`<domain><devices><disk device="disk"><source name="pool/shared"><reservations managed="  "><source type="  " path="  "></source></reservations></source><target dev="sdd"></target></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "sdd" || blank[0].Source != "pool/shared" {
		t.Fatal("blank reservation was not marked")
	}
	for _, xmlText := range []string{
		`<domain><devices><disk device="disk"><source dev="/dev/sdb"><reservations managed="yes"></reservations></source><target dev="sdb"></target></disk></devices></domain>`,
		`<domain><devices><disk device="disk"><source dev="/dev/sdb"><reservations managed="no"><source type="unix" path="/var/run/qemu-pr-helper.sock"></source></reservations></source><target dev="sdb"></target></disk></devices></domain>`,
	} {
		if disksWithoutReservation(xmlText) != nil {
			t.Fatalf("filled reservation was marked: %s", xmlText)
		}
	}
	if disksWithoutReservation(`<domain><devices><lease><lockspace>cluster</lockspace><key>disk</key></lease><disk device="disk"><source dev="/dev/sdb"></source><target dev="sdb"></target></disk></devices></domain>`) == nil {
		t.Fatal("a lease was treated as a reservation")
	}
	if disksWithoutReservation(`<domain><devices><disk device="cdrom"><source dev="/dev/sr0"></source><target dev="sda"></target></disk></devices></domain>`) != nil {
		t.Fatal("optical disk was marked")
	}
	if disksWithoutReservation(`<domain><devices><disk device="floppy"><source file="/images/boot.img"></source><target dev="fda"></target></disk></devices></domain>`) != nil {
		t.Fatal("floppy was marked")
	}
	mixed := disksWithoutReservation(`<domain><devices><disk device="disk"><source dev="/dev/sda"><reservations managed="yes"></reservations></source><target dev="sda"></target></disk><disk device="disk"><source dev="/dev/sdb"></source><target dev="sdb"></target></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "sdb" || mixed[0].Source != "/dev/sdb" {
		t.Fatal("one missing reservation among reserved disks was not marked")
	}
	if disksWithoutReservation("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if disksWithoutReservation("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskReservation(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskReservations": []missingDiskReservation{{Target: "sdb", Source: "/dev/sdb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskreservation", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"磁盘没有写明预留", "reservations", "不改磁盘", "data-tip", "没有写明磁盘租约", "sdb", "/dev/sdb", "未写目标", "光驱不参与"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskreservation", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些数据盘没有填写 reservations") {
		t.Fatal("empty data rendered the missing notice")
	}
}
