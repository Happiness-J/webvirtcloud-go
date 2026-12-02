package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingDiskBurstIOPS(t *testing.T) {
	if !missingDiskBurstIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda" bus="virtio"/></disk></devices></domain>`) {
		t.Fatal("data disk without iotune was not marked")
	}
	if !missingDiskBurstIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><total_iops_sec>2000</total_iops_sec></iotune></disk></devices></domain>`) {
		t.Fatal("total_iops_sec without burst fields was not marked")
	}
	if !missingDiskBurstIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><total_iops_sec_max>4000</total_iops_sec_max></iotune></disk></devices></domain>`) {
		t.Fatal("total_iops_sec_max without length was not marked")
	}
	if !missingDiskBurstIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><total_iops_sec_max_length>1</total_iops_sec_max_length></iotune></disk></devices></domain>`) {
		t.Fatal("total_iops_sec_max_length without max was not marked")
	}
	if !missingDiskBurstIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><read_iops_sec_max>4000</read_iops_sec_max><write_iops_sec_max>4000</write_iops_sec_max><read_iops_sec_max_length>1</read_iops_sec_max_length><write_iops_sec_max_length>1</write_iops_sec_max_length></iotune></disk></devices></domain>`) {
		t.Fatal("read and write burst limits without the total pair were not marked")
	}
	if !missingDiskBurstIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><total_bytes_sec_max>1048576</total_bytes_sec_max><total_bytes_sec_max_length>1</total_bytes_sec_max_length></iotune></disk></devices></domain>`) {
		t.Fatal("byte burst limits without the IOPS pair were not marked")
	}
	if !missingDiskBurstIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><total_iops_sec_max>4000</total_iops_sec_max><total_iops_sec_max_length>1</total_iops_sec_max_length></iotune></disk><disk type="file" device="disk"><target dev="vdb"/></disk></devices></domain>`) {
		t.Fatal("a second data disk without the burst pair was not marked")
	}
	if missingDiskBurstIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><total_iops_sec_max>4000</total_iops_sec_max><total_iops_sec_max_length>1</total_iops_sec_max_length></iotune></disk></devices></domain>`) {
		t.Fatal("both burst fields were marked")
	}
	if missingDiskBurstIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><total_iops_sec_max>0</total_iops_sec_max><total_iops_sec_max_length>0</total_iops_sec_max_length></iotune></disk></devices></domain>`) {
		t.Fatal("explicit zero burst fields were marked")
	}
	if missingDiskBurstIOPS(`<domain><devices><disk type="file" device="cdrom"><target dev="sda"/></disk></devices></domain>`) {
		t.Fatal("optical drive without data disks was marked")
	}
	if missingDiskBurstIOPS(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without disks was marked")
	}
	if missingDiskBurstIOPS("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingDiskBurstIOPS("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskBurstIOPS(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskBurstIOPS": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskburstiops", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘突发 IOPS", "iotune", "total_iops_sec_max", "total_iops_sec_max_length", "短时突发", "不改磁盘", "data-tip", "没有写明磁盘总 IOPS 上限"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskburstiops", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已同时写明磁盘突发 IOPS") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
