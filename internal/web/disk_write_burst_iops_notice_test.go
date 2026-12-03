package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingDiskWriteBurstIOPS(t *testing.T) {
	if !missingDiskWriteBurstIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda" bus="virtio"/></disk></devices></domain>`) {
		t.Fatal("data disk without iotune was not marked")
	}
	if !missingDiskWriteBurstIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><total_iops_sec_max>4000</total_iops_sec_max><total_iops_sec_max_length>1</total_iops_sec_max_length><write_iops_sec>2000</write_iops_sec></iotune></disk></devices></domain>`) {
		t.Fatal("combined burst and sustained write IOPS without the write burst pair were not marked")
	}
	if !missingDiskWriteBurstIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><write_iops_sec_max>4000</write_iops_sec_max></iotune></disk></devices></domain>`) {
		t.Fatal("write burst ceiling without length was not marked")
	}
	if !missingDiskWriteBurstIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><write_iops_sec_max_length>1</write_iops_sec_max_length></iotune></disk></devices></domain>`) {
		t.Fatal("write burst length without ceiling was not marked")
	}
	if !missingDiskWriteBurstIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><read_iops_sec_max>4000</read_iops_sec_max><read_iops_sec_max_length>1</read_iops_sec_max_length></iotune></disk></devices></domain>`) {
		t.Fatal("read burst pair without the write burst pair was not marked")
	}
	if !missingDiskWriteBurstIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><write_iops_sec_max>4000</write_iops_sec_max><write_iops_sec_max_length>1</write_iops_sec_max_length></iotune></disk><disk type="file" device="disk"><target dev="vdb"/></disk></devices></domain>`) {
		t.Fatal("a second data disk without the write burst pair was not marked")
	}
	if missingDiskWriteBurstIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><write_iops_sec_max>4000</write_iops_sec_max><write_iops_sec_max_length>1</write_iops_sec_max_length></iotune></disk></devices></domain>`) {
		t.Fatal("both write burst fields were marked")
	}
	if missingDiskWriteBurstIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><write_iops_sec_max>0</write_iops_sec_max><write_iops_sec_max_length>0</write_iops_sec_max_length></iotune></disk></devices></domain>`) {
		t.Fatal("explicit zero write burst fields were marked")
	}
	if missingDiskWriteBurstIOPS(`<domain><devices><disk type="file" device="cdrom"><target dev="sda"/></disk></devices></domain>`) {
		t.Fatal("optical drive without data disks was marked")
	}
	if missingDiskWriteBurstIOPS(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without disks was marked")
	}
	if missingDiskWriteBurstIOPS("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingDiskWriteBurstIOPS("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskWriteBurstIOPS(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskWriteBurstIOPS": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskwriteburstiops", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘写突发 IOPS", "iotune", "write_iops_sec_max", "write_iops_sec_max_length", "短时写突发", "不改磁盘", "data-tip", "没有写明磁盘突发 IOPS", "没有写明磁盘写 IOPS 上限"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskwriteburstiops", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已同时写明磁盘写突发 IOPS") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
