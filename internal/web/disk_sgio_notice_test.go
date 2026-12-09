package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutSGIO(t *testing.T) {
	if disksWithoutSGIO(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a disk was marked")
	}
	missing := disksWithoutSGIO(`<domain><devices><disk type="block" device="disk"><source dev="/dev/sdb"></source><target dev="sdb" bus="scsi"></target></disk></devices></domain>`)
	if len(missing) != 1 || missing[0].Target != "sdb" || missing[0].Source != "/dev/sdb" {
		t.Fatal("SCSI disk without sgio was not marked")
	}
	blank := disksWithoutSGIO(`<domain><devices><disk device="lun"><source file="/images/data.raw" sgio="  "></source><target dev="sdc" bus="SCSI"></target></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "sdc" || blank[0].Source != "/images/data.raw" {
		t.Fatal("blank sgio was not marked")
	}
	other := disksWithoutSGIO(`<domain><devices><disk device="disk"><source name="pool/lun" sgio="other"></source><target dev="sdd" bus="scsi"></target></disk></devices></domain>`)
	if len(other) != 1 || other[0].Target != "sdd" || other[0].Source != "pool/lun" {
		t.Fatal("unknown sgio was not marked")
	}
	for _, value := range []string{"filtered", "unfiltered", "virtio-scsilun", " Filtered ", "VIRTIO-SCSILUN"} {
		xmlText := `<domain><devices><disk device="disk"><source dev="/dev/sdb" sgio="` + value + `"></source><target dev="sdb" bus="scsi"></target></disk></devices></domain>`
		if disksWithoutSGIO(xmlText) != nil {
			t.Fatalf("known sgio %q was marked", value)
		}
	}
	if disksWithoutSGIO(`<domain><devices><disk device="disk"><source dev="/dev/vdb"></source><target dev="vdb" bus="virtio"></target></disk></devices></domain>`) != nil {
		t.Fatal("non-SCSI disk was marked")
	}
	if disksWithoutSGIO(`<domain><devices><disk device="cdrom"><source dev="/dev/sr0"></source><target dev="sda" bus="scsi"></target></disk></devices></domain>`) != nil {
		t.Fatal("optical disk was marked")
	}
	mixed := disksWithoutSGIO(`<domain><devices><controller type="scsi" model="virtio-scsi"></controller><disk device="disk"><source dev="/dev/sda" sgio="filtered"></source><target dev="sda" bus="scsi"></target></disk><disk device="disk"><source dev="/dev/sdb"></source><target dev="sdb" bus="scsi"></target></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "sdb" || mixed[0].Source != "/dev/sdb" {
		t.Fatal("one unset sgio among known values was not marked")
	}
	if disksWithoutSGIO("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if disksWithoutSGIO("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskSGIO(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskSGIO": []missingDiskSGIO{{Target: "sdb", Source: "/dev/sdb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisksgio", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"磁盘没有写明 SCSI 通用 IO", "filtered", "unfiltered", "virtio-scsilun", "不改磁盘", "data-tip", "没有写明 SCSI 控制器型号", "sdb", "/dev/sdb", "未写目标", "非 SCSI 和光驱不参与"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisksgio", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 SCSI 数据盘没有把 sgio") {
		t.Fatal("empty data rendered the missing notice")
	}
}
