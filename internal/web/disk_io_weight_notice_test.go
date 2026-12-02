package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingDiskIOWeight(t *testing.T) {
	if !missingDiskIOWeight(`<domain><devices><disk type="file" device="disk"><driver name="qemu" type="qcow2" io="native"/><target dev="vda" bus="virtio"/></disk></devices></domain>`) {
		t.Fatal("guest without blkiotune was not marked")
	}
	if !missingDiskIOWeight(`<domain><blkiotune><device><path>/dev/sda</path><read_iops_sec>1000</read_iops_sec></device></blkiotune></domain>`) {
		t.Fatal("blkiotune without weight was not marked")
	}
	if !missingDiskIOWeight(`<domain><blkiotune><device><path>/dev/sda</path><weight>300</weight></device></blkiotune></domain>`) {
		t.Fatal("device-only weight was not marked")
	}
	if missingDiskIOWeight(`<domain><blkiotune><weight>500</weight></blkiotune></domain>`) {
		t.Fatal("domain weight was marked")
	}
	if missingDiskIOWeight(`<domain><devices><disk device="disk"><driver io="threads" queues="4"/></disk></devices><blkiotune><weight>200</weight></blkiotune></domain>`) {
		t.Fatal("weight beside io mode and queue depth was marked")
	}
	if missingDiskIOWeight("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingDiskIOWeight("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskIOWeight(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskIOWeight": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskioweight", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘 IO 权重", "blkiotune", "weight", "默认权重", "不改磁盘", "data-tip", "磁盘 IO 模式留空", "磁盘没有写明队列深度"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskioweight", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已写明磁盘 IO 权重") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
