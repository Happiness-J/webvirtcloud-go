package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingDiskBurstBytes(t *testing.T) {
	if !missingDiskBurstBytes(`<domain><devices><disk type="file" device="disk"><target dev="vda" bus="virtio"/></disk></devices></domain>`) {
		t.Fatal("data disk without iotune was not marked")
	}
	if !missingDiskBurstBytes(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><total_bytes_sec>1048576</total_bytes_sec></iotune></disk></devices></domain>`) {
		t.Fatal("total_bytes_sec without burst fields was not marked")
	}
	if !missingDiskBurstBytes(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><total_bytes_sec_max>2097152</total_bytes_sec_max></iotune></disk></devices></domain>`) {
		t.Fatal("total_bytes_sec_max without length was not marked")
	}
	if !missingDiskBurstBytes(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><total_bytes_sec_max_length>1</total_bytes_sec_max_length></iotune></disk></devices></domain>`) {
		t.Fatal("total_bytes_sec_max_length without max was not marked")
	}
	if !missingDiskBurstBytes(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><read_bytes_sec_max>2097152</read_bytes_sec_max><write_bytes_sec_max>2097152</write_bytes_sec_max><read_bytes_sec_max_length>1</read_bytes_sec_max_length><write_bytes_sec_max_length>1</write_bytes_sec_max_length></iotune></disk></devices></domain>`) {
		t.Fatal("read and write burst limits without the total pair were not marked")
	}
	if !missingDiskBurstBytes(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><total_iops_sec_max>4000</total_iops_sec_max><total_iops_sec_max_length>1</total_iops_sec_max_length></iotune></disk></devices></domain>`) {
		t.Fatal("IOPS burst limits without the byte pair were not marked")
	}
	if !missingDiskBurstBytes(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><total_bytes_sec_max>2097152</total_bytes_sec_max><total_bytes_sec_max_length>1</total_bytes_sec_max_length></iotune></disk><disk type="file" device="disk"><target dev="vdb"/></disk></devices></domain>`) {
		t.Fatal("a second data disk without the burst pair was not marked")
	}
	if missingDiskBurstBytes(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><total_bytes_sec_max>2097152</total_bytes_sec_max><total_bytes_sec_max_length>1</total_bytes_sec_max_length></iotune></disk></devices></domain>`) {
		t.Fatal("both burst fields were marked")
	}
	if missingDiskBurstBytes(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><total_bytes_sec_max>0</total_bytes_sec_max><total_bytes_sec_max_length>0</total_bytes_sec_max_length></iotune></disk></devices></domain>`) {
		t.Fatal("explicit zero burst fields were marked")
	}
	if missingDiskBurstBytes(`<domain><devices><disk type="file" device="cdrom"><target dev="sda"/></disk></devices></domain>`) {
		t.Fatal("optical drive without data disks was marked")
	}
	if missingDiskBurstBytes(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without disks was marked")
	}
	if missingDiskBurstBytes("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingDiskBurstBytes("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskBurstBytes(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskBurstBytes": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskburstbytes", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘突发吞吐", "iotune", "total_bytes_sec_max", "total_bytes_sec_max_length", "短时突发", "不改磁盘", "data-tip", "没有写明磁盘总吞吐上限", "没有写明磁盘突发 IOPS"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskburstbytes", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已同时写明磁盘突发吞吐") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
