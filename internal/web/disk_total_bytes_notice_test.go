package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingDiskTotalBytes(t *testing.T) {
	if !missingDiskTotalBytes(`<domain><devices><disk type="file" device="disk"><target dev="vda" bus="virtio"/></disk></devices></domain>`) {
		t.Fatal("data disk without iotune was not marked")
	}
	if !missingDiskTotalBytes(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><read_bytes_sec>1048576</read_bytes_sec><write_bytes_sec>1048576</write_bytes_sec></iotune></disk></devices></domain>`) {
		t.Fatal("read and write byte limits without total_bytes_sec were not marked")
	}
	if !missingDiskTotalBytes(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><read_iops_sec>1000</read_iops_sec><write_iops_sec>1000</write_iops_sec></iotune></disk></devices></domain>`) {
		t.Fatal("IOPS limits without total_bytes_sec were not marked")
	}
	if !missingDiskTotalBytes(`<domain><devices><disk type="file" device="disk"><target dev="vda"/></disk></devices><blkiotune><weight>500</weight></blkiotune></domain>`) {
		t.Fatal("domain IO weight without total_bytes_sec was not marked")
	}
	if !missingDiskTotalBytes(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><total_bytes_sec>1048576</total_bytes_sec></iotune></disk><disk type="file" device="disk"><target dev="vdb"/></disk></devices></domain>`) {
		t.Fatal("a second data disk without total_bytes_sec was not marked")
	}
	if missingDiskTotalBytes(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><total_bytes_sec>1048576</total_bytes_sec><read_bytes_sec>524288</read_bytes_sec></iotune></disk></devices></domain>`) {
		t.Fatal("total_bytes_sec was marked")
	}
	if missingDiskTotalBytes(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><total_bytes_sec>0</total_bytes_sec></iotune></disk></devices></domain>`) {
		t.Fatal("explicit zero total_bytes_sec was marked")
	}
	if missingDiskTotalBytes(`<domain><devices><disk type="file" device="cdrom"><target dev="sda"/></disk></devices></domain>`) {
		t.Fatal("optical drive without data disks was marked")
	}
	if missingDiskTotalBytes(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without disks was marked")
	}
	if missingDiskTotalBytes("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingDiskTotalBytes("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskTotalBytes(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskTotalBytes": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisktotalbytes", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘总吞吐上限", "iotune", "total_bytes_sec", "合计", "不改磁盘", "data-tip", "没有写明磁盘 IO 权重"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisktotalbytes", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已写明磁盘总吞吐上限") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
