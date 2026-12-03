package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingDiskIOPSSize(t *testing.T) {
	if !missingDiskIOPSSize(`<domain><devices><disk type="file" device="disk"><target dev="vda" bus="virtio"/></disk></devices></domain>`) {
		t.Fatal("data disk without iotune was not marked")
	}
	if !missingDiskIOPSSize(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><total_iops_sec>2000</total_iops_sec></iotune></disk></devices></domain>`) {
		t.Fatal("combined IOPS without size_iops_sec was not marked")
	}
	if !missingDiskIOPSSize(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><total_iops_sec_max>4000</total_iops_sec_max><total_iops_sec_max_length>1</total_iops_sec_max_length></iotune></disk></devices></domain>`) {
		t.Fatal("burst IOPS without size_iops_sec was not marked")
	}
	if !missingDiskIOPSSize(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><read_iops_sec>1000</read_iops_sec><write_iops_sec>1000</write_iops_sec></iotune></disk></devices></domain>`) {
		t.Fatal("read and write IOPS without size_iops_sec were not marked")
	}
	if !missingDiskIOPSSize(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><size_iops_sec>4096</size_iops_sec></iotune></disk><disk type="file" device="disk"><target dev="vdb"/></disk></devices></domain>`) {
		t.Fatal("a second data disk without size_iops_sec was not marked")
	}
	if missingDiskIOPSSize(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><size_iops_sec>4096</size_iops_sec></iotune></disk></devices></domain>`) {
		t.Fatal("size_iops_sec was marked")
	}
	if missingDiskIOPSSize(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><size_iops_sec>0</size_iops_sec></iotune></disk></devices></domain>`) {
		t.Fatal("explicit zero size_iops_sec was marked")
	}
	if missingDiskIOPSSize(`<domain><devices><disk type="file" device="cdrom"><target dev="sda"/></disk></devices></domain>`) {
		t.Fatal("optical drive without data disks was marked")
	}
	if missingDiskIOPSSize(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without disks was marked")
	}
	if missingDiskIOPSSize("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingDiskIOPSSize("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskIOPSSize(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskIOPSSize": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskiopssize", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘 IO 计量大小", "iotune", "size_iops_sec", "默认大小", "不改磁盘", "data-tip", "没有写明磁盘总 IOPS 上限", "没有写明磁盘突发 IOPS"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskiopssize", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已写明磁盘 IO 计量大小") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
