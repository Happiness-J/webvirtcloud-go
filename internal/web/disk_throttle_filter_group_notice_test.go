package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutThrottleFilterGroup(t *testing.T) {
	if disksWithoutThrottleFilterGroup(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("empty devices")
	}
	if disksWithoutThrottleFilterGroup(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"/><target dev="vda" bus="virtio"/><throttlefilter group="shared"/></disk></devices></domain>`) != nil {
		t.Fatal("named filter group")
	}
	if disksWithoutThrottleFilterGroup(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"/><target dev="vda"/><throttlefilter group=" shared "/></disk></devices></domain>`) != nil {
		t.Fatal("trimmed name")
	}
	if disksWithoutThrottleFilterGroup(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"/><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("omitted throttlefilter")
	}
	if disksWithoutThrottleFilterGroup(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"/><target dev="vda"/><iotune><group_name></group_name></iotune></disk></devices></domain>`) != nil {
		t.Fatal("quota group is not the filter group")
	}
	if disksWithoutThrottleFilterGroup(`<domain><devices><disk type="file" device="cdrom"><source file="/images/boot.iso"/><target dev="sda"/><throttlefilter group=""/></disk></devices></domain>`) != nil {
		t.Fatal("optical disk")
	}
	got := disksWithoutThrottleFilterGroup(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"/><target dev="vda"/><throttlefilter group=""/></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" {
		t.Fatalf("empty group: %+v", got)
	}
	spaces := disksWithoutThrottleFilterGroup(`<domain><devices><disk type="block" device="lun"><source dev="/dev/disk/by-id/data"/><target dev="vdb"/><throttlefilter group="  "/></disk></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Target != "vdb" || spaces[0].Source != "/dev/disk/by-id/data" {
		t.Fatalf("blank group: %+v", spaces)
	}
	missing := disksWithoutThrottleFilterGroup(`<domain><devices><disk type="dir" device="disk"><source dir="/images/data"/><target dev="vdc"/><throttlefilter/></disk></devices></domain>`)
	if len(missing) != 1 || missing[0].Source != "/images/data" {
		t.Fatalf("omitted group attribute: %+v", missing)
	}
	volume := disksWithoutThrottleFilterGroup(`<domain><devices><disk type="volume" device="disk"><source pool="pool" volume="vol"/><target dev="vde"/><throttlefilter group=""/></disk></devices></domain>`)
	if len(volume) != 1 || volume[0].Target != "vde" || volume[0].Source != "" {
		t.Fatalf("volume source is not a path: %+v", volume)
	}
	network := disksWithoutThrottleFilterGroup(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/web.qcow2"/><target dev="vdd"/><throttlefilter group="shared"/></disk></devices></domain>`)
	if network != nil {
		t.Fatal("named network filter group")
	}
	untyped := disksWithoutThrottleFilterGroup(`<domain><devices><disk device="disk"><source file="/images/ok.qcow2"/><target dev="vda"/><throttlefilter group="shared"/></disk></devices></domain>`)
	if untyped != nil {
		t.Fatal("omitted device kind is still a data disk when the group is usable")
	}
	blankDevice := disksWithoutThrottleFilterGroup(`<domain><devices><disk device=""><source file="/images/web.qcow2"/><throttlefilter group=""/></disk></devices></domain>`)
	if len(blankDevice) != 1 || blankDevice[0].Target != "" || blankDevice[0].Source != "/images/web.qcow2" {
		t.Fatalf("blank device: %+v", blankDevice)
	}
	nested := disksWithoutThrottleFilterGroup(`<domain><devices><disk type="file" device="disk"><source file="/images/ok.qcow2"/><target dev="vda"/><throttlefilter group="shared"><throttlefilter group=""></throttlefilter></throttlefilter></disk></devices></domain>`)
	if nested != nil {
		t.Fatal("nested throttlefilter")
	}
	outside := disksWithoutThrottleFilterGroup(`<domain><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda"/><throttlefilter group=""/></disk><devices></devices></domain>`)
	if outside != nil {
		t.Fatal("disk outside devices")
	}
	other := disksWithoutThrottleFilterGroup(`<domain><devices><controller type="scsi"><throttlefilter group=""/></controller><disk type="file" device="disk"><source file="/images/ok.qcow2"/><target dev="vda"/><throttlefilter group="shared"/></disk></devices></domain>`)
	if other != nil {
		t.Fatal("controller throttlefilter")
	}
	backing := disksWithoutThrottleFilterGroup(`<domain><devices><disk type="file" device="disk"><source file="/images/ok.qcow2"/><backingStore><throttlefilter group=""/></backingStore><target dev="vda"/><throttlefilter group="shared"/></disk></devices></domain>`)
	if backing != nil {
		t.Fatal("backing throttlefilter")
	}
	wrapper := disksWithoutThrottleFilterGroup(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"/><target dev="vda"/><throttlefilters><throttlefilter group=""/></throttlefilters></disk></devices></domain>`)
	if wrapper != nil {
		t.Fatal("wrapped throttlefilter is not a direct disk child")
	}
	laterValid := disksWithoutThrottleFilterGroup(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"/><target dev="vdl"/><throttlefilter group=""/><throttlefilter group="shared"/></disk></devices></domain>`)
	if len(laterValid) != 1 || laterValid[0].Target != "vdl" {
		t.Fatalf("an invalid group stays marked beside a later usable one: %+v", laterValid)
	}
	if disksWithoutThrottleFilterGroup("<not") != nil {
		t.Fatal("unreadable")
	}
	if disksWithoutThrottleFilterGroup("  ") != nil {
		t.Fatal("blank document")
	}
}

func TestVMDetailRendersMissingDiskThrottleFilterGroup(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskThrottleFilterGroups": []missingDiskThrottleFilterGroup{{Target: "vda", Source: "/images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskthrottlefiltergroup", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘限流过滤组", "throttlefilter", "不显示组名", "不改磁盘", "data-tip", "没有写明磁盘限额组", "vda", "/images/web.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "group=") || strings.Contains(body, ">shared<") {
		t.Fatal("notice showed the group name")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskthrottlefiltergroup", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些数据盘已填写 throttlefilter") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 throttlefilter，没有数据盘，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
