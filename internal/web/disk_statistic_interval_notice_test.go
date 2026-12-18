package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutStatisticInterval(t *testing.T) {
	if disksWithoutStatisticInterval(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("no disks")
	}
	if disksWithoutStatisticInterval(`<domain><devices><disk type="file" device="disk"><driver type="qcow2"><statistics><statistic interval="10"></statistic></statistics></driver><source file="/images/web.qcow2"></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("usable interval")
	}
	if disksWithoutStatisticInterval(`<domain><devices><disk type="file" device="disk"><driver type="qcow2"><statistics><statistic interval="0"></statistic></statistics></driver><source file="/images/web.qcow2"></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("zero is a non-negative integer")
	}
	if disksWithoutStatisticInterval(`<domain><devices><disk type="file" device="disk"><driver type="qcow2"><statistics></statistics></driver><source file="/images/web.qcow2"></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("statistics without a statistic")
	}
	if disksWithoutStatisticInterval(`<domain><devices><disk type="file" device="disk"><driver type="qcow2"><statistics><statistic></statistic></statistics></driver><source file="/images/web.qcow2"></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("omitted interval")
	}
	if disksWithoutStatisticInterval(`<domain><devices><disk type="file" device="cdrom"><driver type="raw"><statistics><statistic interval=""></statistic></statistics></driver><source file="/images/boot.iso"></source><target dev="sda"></target></disk></devices></domain>`) != nil {
		t.Fatal("optical disk")
	}
	got := disksWithoutStatisticInterval(`<domain><devices><disk type="file" device="disk"><driver type="qcow2"><statistics><statistic interval=""></statistic></statistics></driver><source file="/images/web.qcow2"></source><target dev="vda"></target></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" {
		t.Fatalf("blank: %+v", got)
	}
	spaces := disksWithoutStatisticInterval(`<domain><devices><disk type="block" device="lun"><driver><statistics><statistic interval="  "></statistic></statistics></driver><source dev="/dev/disk/by-id/data"></source><target dev="vdb"></target></disk></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Target != "vdb" || spaces[0].Source != "/dev/disk/by-id/data" {
		t.Fatalf("spaces: %+v", spaces)
	}
	named := disksWithoutStatisticInterval(`<domain><devices><disk type="volume" device="disk"><driver><statistics><statistic interval="n"></statistic></statistics></driver><source name="pool/vol"></source><target dev="vdc"></target></disk></devices></domain>`)
	if len(named) != 1 || named[0].Source != "pool/vol" {
		t.Fatalf("named source: %+v", named)
	}
	negative := disksWithoutStatisticInterval(`<domain><devices><disk type="file" device="disk"><driver><statistics><statistic interval="-1"></statistic></statistics></driver><source file="/images/data.qcow2"></source><target dev="vdd"></target></disk></devices></domain>`)
	if len(negative) != 1 || negative[0].Target != "vdd" {
		t.Fatalf("negative: %+v", negative)
	}
	fraction := disksWithoutStatisticInterval(`<domain><devices><disk type="file" device="disk"><driver><statistics><statistic interval="1.5"></statistic></statistics></driver><source file="/images/data.qcow2"></source></disk></devices></domain>`)
	if len(fraction) != 1 || fraction[0].Source != "/images/data.qcow2" || fraction[0].Target != "" {
		t.Fatalf("fraction: %+v", fraction)
	}
	leading := disksWithoutStatisticInterval(`<domain><devices><disk type="file" device="disk"><driver><statistics><statistic interval="01"></statistic></statistics></driver><source file="/images/data.qcow2"></source><target dev="vde"></target></disk></devices></domain>`)
	if len(leading) != 1 || leading[0].Target != "vde" {
		t.Fatalf("leading zero: %+v", leading)
	}
	cache := disksWithoutStatisticInterval(`<domain><devices><disk type="file" device="disk"><driver type="qcow2"><metadata_cache><max_size></max_size></metadata_cache><statistics><statistic interval="5"></statistic></statistics></driver><source file="/images/ok.qcow2"></source><target dev="vda"></target></disk></devices></domain>`)
	if cache != nil {
		t.Fatalf("metadata cache does not replace interval: %+v", cache)
	}
	backing := disksWithoutStatisticInterval(`<domain><devices><disk type="file" device="disk"><driver type="qcow2"><statistics><statistic interval="5"></statistic></statistics></driver><source file="/images/ok.qcow2"></source><backingStore><format type="qcow2"><statistics><statistic interval=""></statistic></statistics></format></backingStore><target dev="vda"></target></disk></devices></domain>`)
	if backing != nil {
		t.Fatalf("backing driver: %+v", backing)
	}
	nested := disksWithoutStatisticInterval(`<domain><devices><disk type="file" device="disk"><driver type="qcow2"><statistics><group><statistic interval=""></statistic></group></statistics></driver><source file="/images/data.qcow2"></source><target dev="vda"></target></disk></devices></domain>`)
	if nested != nil {
		t.Fatalf("nested statistic: %+v", nested)
	}
	outside := disksWithoutStatisticInterval(`<domain><disk type="file" device="disk"><driver><statistics><statistic interval=""></statistic></statistics></driver><source file="/images/data.qcow2"></source><target dev="vda"></target></disk><devices></devices></domain>`)
	if outside != nil {
		t.Fatalf("outside devices: %+v", outside)
	}
	otherDevice := disksWithoutStatisticInterval(`<domain><devices><filesystem><driver><statistics><statistic interval=""></statistic></statistics></driver></filesystem><disk type="file" device="disk"><driver type="qcow2"><statistics><statistic interval="16"></statistic></statistics></driver><source file="/images/ok.qcow2"></source><target dev="vda"></target></disk></devices></domain>`)
	if otherDevice != nil {
		t.Fatalf("other device: %+v", otherDevice)
	}
	oneBad := disksWithoutStatisticInterval(`<domain><devices><disk type="file" device="disk"><driver type="qcow2"><statistics><statistic interval="10"></statistic><statistic interval=""></statistic></statistics></driver><source file="/images/data.qcow2"></source><target dev="vda"></target></disk></devices></domain>`)
	if len(oneBad) != 1 || oneBad[0].Target != "vda" {
		t.Fatalf("one invalid among several: %+v", oneBad)
	}
	mixed := disksWithoutStatisticInterval(`<domain><devices><disk type="file" device="disk"><driver type="qcow2"><statistics><statistic interval="1"></statistic></statistics></driver><source file="/images/ok.qcow2"></source><target dev="vda"></target></disk><disk type="file" device="cdrom"><driver><statistics><statistic interval=""></statistic></statistics></driver><source file="/images/boot.iso"></source><target dev="sda"></target></disk><disk type="file" device="disk"><driver type="raw"><statistics><statistic interval="seconds"></statistic></statistics></driver><source file="/images/data.raw"></source><target dev="vdb"></target></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "vdb" || mixed[0].Source != "/images/data.raw" {
		t.Fatalf("mixed: %+v", mixed)
	}
	if disksWithoutStatisticInterval("<not") != nil {
		t.Fatal("unreadable")
	}
	if disksWithoutStatisticInterval("  ") != nil {
		t.Fatal("blank document")
	}
}

func TestVMDetailRendersMissingDiskStatisticInterval(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskStatisticIntervals": []missingDiskStatisticInterval{{Target: "vda", Source: "/images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskstatisticinterval", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘统计间隔", "statistic", "interval", "不显示间隔", "不改磁盘", "data-tip", "没有写明磁盘元数据缓存", "vda", "/images/web.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "interval=\"") || strings.Contains(body, "interval=") {
		t.Fatal("notice showed an interval value")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskstatisticinterval", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些数据盘已填写 statistic interval") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 interval，没有数据盘，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
