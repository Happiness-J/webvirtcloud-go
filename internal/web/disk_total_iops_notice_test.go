package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingDiskTotalIOPS(t *testing.T) {
	if !missingDiskTotalIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda" bus="virtio"/></disk></devices></domain>`) {
		t.Fatal("data disk without iotune was not marked")
	}
	if !missingDiskTotalIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><read_iops_sec>1000</read_iops_sec><write_iops_sec>1000</write_iops_sec></iotune></disk></devices></domain>`) {
		t.Fatal("read and write IOPS limits without total_iops_sec were not marked")
	}
	if !missingDiskTotalIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><total_bytes_sec>1048576</total_bytes_sec></iotune></disk></devices></domain>`) {
		t.Fatal("total byte throughput without total_iops_sec was not marked")
	}
	if !missingDiskTotalIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/></disk></devices><blkiotune><weight>500</weight></blkiotune></domain>`) {
		t.Fatal("domain IO weight without total_iops_sec was not marked")
	}
	if !missingDiskTotalIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><total_iops_sec>2000</total_iops_sec></iotune></disk><disk type="file" device="disk"><target dev="vdb"/></disk></devices></domain>`) {
		t.Fatal("a second data disk without total_iops_sec was not marked")
	}
	if missingDiskTotalIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><total_iops_sec>2000</total_iops_sec><read_iops_sec>1000</read_iops_sec></iotune></disk></devices></domain>`) {
		t.Fatal("total_iops_sec was marked")
	}
	if missingDiskTotalIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><total_iops_sec>0</total_iops_sec></iotune></disk></devices></domain>`) {
		t.Fatal("explicit zero total_iops_sec was marked")
	}
	if missingDiskTotalIOPS(`<domain><devices><disk type="file" device="cdrom"><target dev="sda"/></disk></devices></domain>`) {
		t.Fatal("optical drive without data disks was marked")
	}
	if missingDiskTotalIOPS(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without disks was marked")
	}
	if missingDiskTotalIOPS("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingDiskTotalIOPS("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskTotalIOPS(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskTotalIOPS": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisktotaliops", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘总 IOPS 上限", "iotune", "total_iops_sec", "合计", "不改磁盘", "data-tip", "没有写明磁盘总吞吐上限", "没有写明磁盘 IO 权重"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisktotaliops", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已写明磁盘总 IOPS 上限") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
