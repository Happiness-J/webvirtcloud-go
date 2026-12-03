package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingDiskGroupName(t *testing.T) {
	if !missingDiskGroupName(`<domain><devices><disk type="file" device="disk"><target dev="vda" bus="virtio"/></disk></devices></domain>`) {
		t.Fatal("data disk without iotune was not marked")
	}
	if !missingDiskGroupName(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><total_bytes_sec>1048576</total_bytes_sec></iotune></disk></devices></domain>`) {
		t.Fatal("combined throughput without group_name was not marked")
	}
	if !missingDiskGroupName(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><total_iops_sec>2000</total_iops_sec></iotune></disk></devices></domain>`) {
		t.Fatal("combined IOPS without group_name was not marked")
	}
	if !missingDiskGroupName(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><group_name>   </group_name></iotune></disk></devices></domain>`) {
		t.Fatal("blank group_name was not marked")
	}
	if !missingDiskGroupName(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><group_name>shared</group_name></iotune></disk><disk type="file" device="disk"><target dev="vdb"/></disk></devices></domain>`) {
		t.Fatal("a second data disk without group_name was not marked")
	}
	if missingDiskGroupName(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><group_name>shared</group_name></iotune></disk></devices></domain>`) {
		t.Fatal("group_name was marked")
	}
	if missingDiskGroupName(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><group_name>0</group_name></iotune></disk></devices></domain>`) {
		t.Fatal("explicit group name zero was marked")
	}
	if missingDiskGroupName(`<domain><devices><disk type="file" device="cdrom"><target dev="sda"/></disk></devices></domain>`) {
		t.Fatal("optical drive without data disks was marked")
	}
	if missingDiskGroupName(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without disks was marked")
	}
	if missingDiskGroupName("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingDiskGroupName("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskGroupName(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskGroupName": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskgroupname", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘限额组", "iotune", "group_name", "各自计算限额", "不改磁盘", "data-tip", "没有写明磁盘总吞吐上限", "没有写明磁盘 IO 权重"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskgroupname", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已写明磁盘限额组") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
