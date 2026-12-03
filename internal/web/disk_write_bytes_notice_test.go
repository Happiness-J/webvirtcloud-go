package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingDiskWriteBytes(t *testing.T) {
	if !missingDiskWriteBytes(`<domain><devices><disk type="file" device="disk"><target dev="vda" bus="virtio"/></disk></devices></domain>`) {
		t.Fatal("data disk without iotune was not marked")
	}
	if !missingDiskWriteBytes(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><total_bytes_sec>1048576</total_bytes_sec><read_bytes_sec>1048576</read_bytes_sec></iotune></disk></devices></domain>`) {
		t.Fatal("combined and read limits without write_bytes_sec were not marked")
	}
	if !missingDiskWriteBytes(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><write_iops_sec>1000</write_iops_sec></iotune></disk></devices></domain>`) {
		t.Fatal("write IOPS without write_bytes_sec was not marked")
	}
	if !missingDiskWriteBytes(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><write_bytes_sec>1048576</write_bytes_sec></iotune></disk><disk type="file" device="disk"><target dev="vdb"/></disk></devices></domain>`) {
		t.Fatal("a second data disk without write_bytes_sec was not marked")
	}
	if missingDiskWriteBytes(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><write_bytes_sec>1048576</write_bytes_sec></iotune></disk></devices></domain>`) {
		t.Fatal("write_bytes_sec was marked")
	}
	if missingDiskWriteBytes(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><write_bytes_sec>0</write_bytes_sec></iotune></disk></devices></domain>`) {
		t.Fatal("explicit zero write_bytes_sec was marked")
	}
	if missingDiskWriteBytes(`<domain><devices><disk type="file" device="cdrom"><target dev="sda"/></disk></devices></domain>`) {
		t.Fatal("optical drive without data disks was marked")
	}
	if missingDiskWriteBytes(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without disks was marked")
	}
	if missingDiskWriteBytes("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingDiskWriteBytes("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskWriteBytes(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskWriteBytes": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskwritebytes", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘写吞吐上限", "iotune", "write_bytes_sec", "写方向", "不改磁盘", "data-tip", "没有写明磁盘总吞吐上限", "没有写明磁盘读吞吐上限"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskwritebytes", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已写明磁盘写吞吐上限") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
