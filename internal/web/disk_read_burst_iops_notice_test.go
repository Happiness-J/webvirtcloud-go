package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingDiskReadBurstIOPS(t *testing.T) {
	if !missingDiskReadBurstIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda" bus="virtio"/></disk></devices></domain>`) {
		t.Fatal("data disk without iotune was not marked")
	}
	if !missingDiskReadBurstIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><total_iops_sec_max>4000</total_iops_sec_max><total_iops_sec_max_length>1</total_iops_sec_max_length><read_iops_sec>2000</read_iops_sec></iotune></disk></devices></domain>`) {
		t.Fatal("combined burst and sustained read IOPS without the read burst pair were not marked")
	}
	if !missingDiskReadBurstIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><read_iops_sec_max>4000</read_iops_sec_max></iotune></disk></devices></domain>`) {
		t.Fatal("read burst ceiling without length was not marked")
	}
	if !missingDiskReadBurstIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><read_iops_sec_max_length>1</read_iops_sec_max_length></iotune></disk></devices></domain>`) {
		t.Fatal("read burst length without ceiling was not marked")
	}
	if !missingDiskReadBurstIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><write_iops_sec_max>4000</write_iops_sec_max><write_iops_sec_max_length>1</write_iops_sec_max_length></iotune></disk></devices></domain>`) {
		t.Fatal("write burst pair without the read burst pair was not marked")
	}
	if !missingDiskReadBurstIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><read_iops_sec_max>4000</read_iops_sec_max><read_iops_sec_max_length>1</read_iops_sec_max_length></iotune></disk><disk type="file" device="disk"><target dev="vdb"/></disk></devices></domain>`) {
		t.Fatal("a second data disk without the read burst pair was not marked")
	}
	if missingDiskReadBurstIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><read_iops_sec_max>4000</read_iops_sec_max><read_iops_sec_max_length>1</read_iops_sec_max_length></iotune></disk></devices></domain>`) {
		t.Fatal("both read burst fields were marked")
	}
	if missingDiskReadBurstIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><read_iops_sec_max>0</read_iops_sec_max><read_iops_sec_max_length>0</read_iops_sec_max_length></iotune></disk></devices></domain>`) {
		t.Fatal("explicit zero read burst fields were marked")
	}
	if missingDiskReadBurstIOPS(`<domain><devices><disk type="file" device="cdrom"><target dev="sda"/></disk></devices></domain>`) {
		t.Fatal("optical drive without data disks was marked")
	}
	if missingDiskReadBurstIOPS(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without disks was marked")
	}
	if missingDiskReadBurstIOPS("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingDiskReadBurstIOPS("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskReadBurstIOPS(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskReadBurstIOPS": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskreadburstiops", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘读突发 IOPS", "iotune", "read_iops_sec_max", "read_iops_sec_max_length", "短时读突发", "不改磁盘", "data-tip", "没有写明磁盘突发 IOPS", "没有写明磁盘读 IOPS 上限"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskreadburstiops", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已同时写明磁盘读突发 IOPS") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
