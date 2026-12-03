package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingDiskWriteIOPS(t *testing.T) {
	if !missingDiskWriteIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda" bus="virtio"/></disk></devices></domain>`) {
		t.Fatal("data disk without iotune was not marked")
	}
	if !missingDiskWriteIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><total_iops_sec>2000</total_iops_sec><write_bytes_sec>1048576</write_bytes_sec></iotune></disk></devices></domain>`) {
		t.Fatal("combined IOPS and write bytes without write_iops_sec were not marked")
	}
	if !missingDiskWriteIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><read_iops_sec>1000</read_iops_sec></iotune></disk></devices></domain>`) {
		t.Fatal("read IOPS without write_iops_sec was not marked")
	}
	if !missingDiskWriteIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><write_iops_sec>1000</write_iops_sec></iotune></disk><disk type="file" device="disk"><target dev="vdb"/></disk></devices></domain>`) {
		t.Fatal("a second data disk without write_iops_sec was not marked")
	}
	if missingDiskWriteIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><write_iops_sec>1000</write_iops_sec></iotune></disk></devices></domain>`) {
		t.Fatal("write_iops_sec was marked")
	}
	if missingDiskWriteIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><write_iops_sec>0</write_iops_sec></iotune></disk></devices></domain>`) {
		t.Fatal("explicit zero write_iops_sec was marked")
	}
	if missingDiskWriteIOPS(`<domain><devices><disk type="file" device="cdrom"><target dev="sda"/></disk></devices></domain>`) {
		t.Fatal("optical drive without data disks was marked")
	}
	if missingDiskWriteIOPS(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without disks was marked")
	}
	if missingDiskWriteIOPS("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingDiskWriteIOPS("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskWriteIOPS(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskWriteIOPS": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskwriteiops", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘写 IOPS 上限", "iotune", "write_iops_sec", "写方向", "不改磁盘", "data-tip", "没有写明磁盘总 IOPS 上限", "没有写明磁盘写吞吐上限"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskwriteiops", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已写明磁盘写 IOPS 上限") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
