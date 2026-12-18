package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutShareBacking(t *testing.T) {
	if disksWithoutShareBacking(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("empty devices")
	}
	if disksWithoutShareBacking(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"/><target dev="vda" bus="virtio"/><transient shareBacking="yes"/></disk></devices></domain>`) != nil {
		t.Fatal("yes share backing")
	}
	if disksWithoutShareBacking(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"/><target dev="vda"/><transient shareBacking=" no "/></disk></devices></domain>`) != nil {
		t.Fatal("trimmed no share backing")
	}
	if disksWithoutShareBacking(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"/><target dev="vda"/><transient/></disk></devices></domain>`) != nil {
		t.Fatal("omitted share backing")
	}
	if disksWithoutShareBacking(`<domain><devices><disk type="file" device="disk" transient="yes"><source file="/images/web.qcow2"/><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("transient attribute is not the share backing")
	}
	if disksWithoutShareBacking(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"/><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("omitted transient")
	}
	if disksWithoutShareBacking(`<domain><devices><disk type="file" device="cdrom"><source file="/images/boot.iso"/><target dev="sda"/><transient shareBacking=""/></disk></devices></domain>`) != nil {
		t.Fatal("optical disk")
	}
	got := disksWithoutShareBacking(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"/><target dev="vda"/><transient shareBacking=""/></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" {
		t.Fatalf("empty share backing: %+v", got)
	}
	spaces := disksWithoutShareBacking(`<domain><devices><disk type="block" device="lun"><source dev="/dev/disk/by-id/data"/><target dev="vdb"/><transient shareBacking="  "/></disk></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Target != "vdb" || spaces[0].Source != "/dev/disk/by-id/data" {
		t.Fatalf("blank share backing: %+v", spaces)
	}
	word := disksWithoutShareBacking(`<domain><devices><disk type="dir" device="disk"><source dir="/images/data"/><target dev="vdc"/><transient shareBacking="on"/></disk></devices></domain>`)
	if len(word) != 1 || word[0].Source != "/images/data" {
		t.Fatalf("on is not yes or no: %+v", word)
	}
	upper := disksWithoutShareBacking(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/web.qcow2"/><target dev="vdd"/><transient shareBacking="YES"/></disk></devices></domain>`)
	if upper != nil {
		t.Fatal("case does not matter")
	}
	volume := disksWithoutShareBacking(`<domain><devices><disk type="volume" device="disk"><source pool="pool" volume="vol"/><target dev="vde"/><transient shareBacking="maybe"/></disk></devices></domain>`)
	if len(volume) != 1 || volume[0].Target != "vde" || volume[0].Source != "" {
		t.Fatalf("volume source is not a path: %+v", volume)
	}
	untyped := disksWithoutShareBacking(`<domain><devices><disk device="disk"><source file="/images/ok.qcow2"/><target dev="vda"/><transient shareBacking="no"/></disk></devices></domain>`)
	if untyped != nil {
		t.Fatal("omitted device kind is still a data disk when the share backing is usable")
	}
	blankDevice := disksWithoutShareBacking(`<domain><devices><disk device=""><source file="/images/web.qcow2"/><transient shareBacking="shared"/></disk></devices></domain>`)
	if len(blankDevice) != 1 || blankDevice[0].Target != "" || blankDevice[0].Source != "/images/web.qcow2" {
		t.Fatalf("blank device: %+v", blankDevice)
	}
	nested := disksWithoutShareBacking(`<domain><devices><disk type="file" device="disk"><source file="/images/ok.qcow2"/><target dev="vda"/><transient shareBacking="yes"><transient shareBacking=""></transient></transient></disk></devices></domain>`)
	if nested != nil {
		t.Fatal("nested transient")
	}
	outside := disksWithoutShareBacking(`<domain><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda"/><transient shareBacking=""/></disk><devices></devices></domain>`)
	if outside != nil {
		t.Fatal("disk outside devices")
	}
	other := disksWithoutShareBacking(`<domain><devices><controller type="scsi"><transient shareBacking=""/></controller><disk type="file" device="disk"><source file="/images/ok.qcow2"/><target dev="vda"/><transient shareBacking="no"/></disk></devices></domain>`)
	if other != nil {
		t.Fatal("controller transient")
	}
	backing := disksWithoutShareBacking(`<domain><devices><disk type="file" device="disk"><source file="/images/ok.qcow2"/><backingStore><transient shareBacking=""/></backingStore><target dev="vda"/><transient shareBacking="yes"/></disk></devices></domain>`)
	if backing != nil {
		t.Fatal("backing transient")
	}
	laterValid := disksWithoutShareBacking(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"/><target dev="vdl"/><transient shareBacking=""/><transient shareBacking="no"/></disk></devices></domain>`)
	if len(laterValid) != 1 || laterValid[0].Target != "vdl" {
		t.Fatalf("an invalid share backing stays marked beside a later usable one: %+v", laterValid)
	}
	if disksWithoutShareBacking("<not") != nil {
		t.Fatal("unreadable")
	}
	if disksWithoutShareBacking("  ") != nil {
		t.Fatal("blank document")
	}
}

func TestVMDetailRendersMissingDiskShareBacking(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskShareBackings": []missingDiskShareBacking{{Target: "vda", Source: "/images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisksharebacking", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘瞬时共享后端", "shareBacking", "不显示开关", "不改磁盘", "data-tip", "磁盘仍是瞬时盘", "vda", "/images/web.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "shareBacking=") || strings.Contains(body, ">yes<") || strings.Contains(body, ">no<") {
		t.Fatal("notice showed the switch")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisksharebacking", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些数据盘已填写 shareBacking") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 shareBacking，没有数据盘，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
