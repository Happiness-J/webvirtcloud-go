package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutMetadataCache(t *testing.T) {
	if disksWithoutMetadataCache(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("no disk")
	}
	if disksWithoutMetadataCache(`<domain><devices><disk type="file" device="disk"><driver type="qcow2"><metadata_cache><max_size unit="MiB">128</max_size></metadata_cache></driver><source file="/images/web.qcow2"></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("scaled limit")
	}
	if disksWithoutMetadataCache(`<domain><devices><disk type="file" device="disk"><driver type="qcow2"><metadata_cache><max_size>0</max_size></metadata_cache></driver><source file="/images/web.qcow2"></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("bare zero")
	}
	if disksWithoutMetadataCache(`<domain><devices><disk type="file" device="disk"><driver type="qcow2"><metadata_cache></metadata_cache></driver><source file="/images/web.qcow2"></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("omitted max size")
	}
	if disksWithoutMetadataCache(`<domain><devices><disk type="file" device="disk"><driver type="qcow2"></driver><source file="/images/web.qcow2"></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("omitted cache")
	}
	if disksWithoutMetadataCache(`<domain><devices><disk type="file" device="cdrom"><driver type="raw"><metadata_cache><max_size></max_size></metadata_cache></driver><source file="/images/boot.iso"></source><target dev="sda"></target></disk></devices></domain>`) != nil {
		t.Fatal("optical")
	}
	got := disksWithoutMetadataCache(`<domain><devices><disk type="file" device="disk"><driver type="qcow2"><metadata_cache><max_size></max_size></metadata_cache></driver><source file="/images/web.qcow2"></source><target dev="vda"></target></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" {
		t.Fatalf("empty: %+v", got)
	}
	blank := disksWithoutMetadataCache(`<domain><devices><disk type="file" device="lun"><driver type="qcow2"><metadata_cache><max_size unit="MiB">  </max_size></metadata_cache></driver><source dev="/dev/data"></source><target dev="vdb"></target></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "vdb" || blank[0].Source != "/dev/data" {
		t.Fatalf("blank: %+v", blank)
	}
	spaced := disksWithoutMetadataCache(`<domain><devices><disk type="file" device="floppy"><driver type="raw"><metadata_cache><max_size unit=" KiB "> 64 </max_size></metadata_cache></driver><source file="/images/floppy.img"></source><target dev="fda"></target></disk></devices></domain>`)
	if spaced != nil {
		t.Fatalf("spaced scaled: %+v", spaced)
	}
	badUnit := disksWithoutMetadataCache(`<domain><devices><disk device="disk"><driver type="qcow2"><metadata_cache><max_size unit="sectors">8</max_size></metadata_cache></driver><source name="pool/vol"></source><target dev="vdc"></target></disk></devices></domain>`)
	if len(badUnit) != 1 || badUnit[0].Target != "vdc" || badUnit[0].Source != "pool/vol" {
		t.Fatalf("bad unit: %+v", badUnit)
	}
	negative := disksWithoutMetadataCache(`<domain><devices><disk type="file" device="disk"><driver><metadata_cache><max_size>-1</max_size></metadata_cache></driver><source file="/images/data.qcow2"></source><target dev="vdd"></target></disk></devices></domain>`)
	if len(negative) != 1 || negative[0].Target != "vdd" {
		t.Fatalf("negative: %+v", negative)
	}
	fraction := disksWithoutMetadataCache(`<domain><devices><disk type="file" device="disk"><driver><metadata_cache><max_size unit="KiB">1.5</max_size></metadata_cache></driver><source file="/images/data.qcow2"></source></disk></devices></domain>`)
	if len(fraction) != 1 || fraction[0].Source != "/images/data.qcow2" {
		t.Fatalf("fraction: %+v", fraction)
	}
	format := disksWithoutMetadataCache(`<domain><devices><disk type="file" device="disk"><driver type=""><metadata_cache><max_size unit="MiB">32</max_size></metadata_cache></driver><source file="/images/ok.qcow2"></source><target dev="vda"></target></disk></devices></domain>`)
	if format != nil {
		t.Fatalf("format does not replace cache: %+v", format)
	}
	backing := disksWithoutMetadataCache(`<domain><devices><disk type="file" device="disk"><driver type="qcow2"><metadata_cache><max_size unit="MiB">32</max_size></metadata_cache></driver><source file="/images/ok.qcow2"></source><backingStore><format type="qcow2"><metadata_cache><max_size></max_size></metadata_cache></format></backingStore><target dev="vda"></target></disk></devices></domain>`)
	if backing != nil {
		t.Fatalf("backing format: %+v", backing)
	}
	nested := disksWithoutMetadataCache(`<domain><devices><disk type="file" device="disk"><driver type="qcow2"><metadata_cache><max_size unit="MiB">32<note></note></max_size></metadata_cache></driver><source file="/images/data.qcow2"></source><target dev="vda"></target></disk></devices></domain>`)
	if len(nested) != 1 {
		t.Fatalf("nested markup: %+v", nested)
	}
	outside := disksWithoutMetadataCache(`<domain><disk type="file" device="disk"><driver><metadata_cache><max_size></max_size></metadata_cache></driver><source file="/images/data.qcow2"></source><target dev="vda"></target></disk><devices></devices></domain>`)
	if outside != nil {
		t.Fatalf("outside devices: %+v", outside)
	}
	otherDevice := disksWithoutMetadataCache(`<domain><devices><filesystem><driver><metadata_cache><max_size></max_size></metadata_cache></driver></filesystem><disk type="file" device="disk"><driver type="qcow2"><metadata_cache><max_size>16</max_size></metadata_cache></driver><source file="/images/ok.qcow2"></source><target dev="vda"></target></disk></devices></domain>`)
	if otherDevice != nil {
		t.Fatalf("other device: %+v", otherDevice)
	}
	statistics := disksWithoutMetadataCache(`<domain><devices><disk type="file" device="disk"><driver type="qcow2"><statistics><statistic interval=""></statistic></statistics></driver><source file="/images/ok.qcow2"></source><target dev="vda"></target></disk></devices></domain>`)
	if statistics != nil {
		t.Fatalf("statistics interval: %+v", statistics)
	}
	mixed := disksWithoutMetadataCache(`<domain><devices><disk type="file" device="disk"><driver type="qcow2"><metadata_cache><max_size unit="GiB">1</max_size></metadata_cache></driver><source file="/images/ok.qcow2"></source><target dev="vda"></target></disk><disk type="file" device="cdrom"><driver><metadata_cache><max_size></max_size></metadata_cache></driver><source file="/images/boot.iso"></source><target dev="sda"></target></disk><disk type="file" device="disk"><driver type="raw"><metadata_cache><max_size unit="bytes"></max_size></metadata_cache></driver><source file="/images/data.raw"></source><target dev="vdb"></target></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "vdb" || mixed[0].Source != "/images/data.raw" {
		t.Fatalf("mixed: %+v", mixed)
	}
	if disksWithoutMetadataCache("<not") != nil {
		t.Fatal("unreadable")
	}
	if disksWithoutMetadataCache("  ") != nil {
		t.Fatal("blank document")
	}
}

func TestVMDetailRendersMissingDiskMetadataCache(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskMetadataCaches": []missingDiskMetadataCache{{Target: "vda", Source: "/images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskmetadatacache", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘元数据缓存", "metadata_cache", "max_size", "不显示上限", "不改磁盘", "data-tip", "没有写明磁盘格式", "vda", "/images/web.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "max_size>") || strings.Contains(body, "unit=") {
		t.Fatal("notice showed a limit value")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskmetadatacache", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些数据盘已填写 metadata_cache max_size") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 max_size，没有数据盘，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
