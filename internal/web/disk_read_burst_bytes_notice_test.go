package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingDiskReadBurstBytes(t *testing.T) {
	if !missingDiskReadBurstBytes(`<domain><devices><disk type="file" device="disk"><target dev="vda" bus="virtio"/></disk></devices></domain>`) {
		t.Fatal("data disk without iotune was not marked")
	}
	if !missingDiskReadBurstBytes(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><total_bytes_sec_max>2097152</total_bytes_sec_max><total_bytes_sec_max_length>1</total_bytes_sec_max_length><read_bytes_sec>1048576</read_bytes_sec></iotune></disk></devices></domain>`) {
		t.Fatal("combined burst and sustained read bytes without the read burst pair were not marked")
	}
	if !missingDiskReadBurstBytes(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><read_bytes_sec_max>2097152</read_bytes_sec_max></iotune></disk></devices></domain>`) {
		t.Fatal("read burst ceiling without length was not marked")
	}
	if !missingDiskReadBurstBytes(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><read_bytes_sec_max_length>1</read_bytes_sec_max_length></iotune></disk></devices></domain>`) {
		t.Fatal("read burst length without ceiling was not marked")
	}
	if !missingDiskReadBurstBytes(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><write_bytes_sec_max>2097152</write_bytes_sec_max><write_bytes_sec_max_length>1</write_bytes_sec_max_length></iotune></disk></devices></domain>`) {
		t.Fatal("write burst pair without the read burst pair was not marked")
	}
	if !missingDiskReadBurstBytes(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><read_bytes_sec_max>2097152</read_bytes_sec_max><read_bytes_sec_max_length>1</read_bytes_sec_max_length></iotune></disk><disk type="file" device="disk"><target dev="vdb"/></disk></devices></domain>`) {
		t.Fatal("a second data disk without the read burst pair was not marked")
	}
	if missingDiskReadBurstBytes(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><read_bytes_sec_max>2097152</read_bytes_sec_max><read_bytes_sec_max_length>1</read_bytes_sec_max_length></iotune></disk></devices></domain>`) {
		t.Fatal("both read burst fields were marked")
	}
	if missingDiskReadBurstBytes(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><iotune><read_bytes_sec_max>0</read_bytes_sec_max><read_bytes_sec_max_length>0</read_bytes_sec_max_length></iotune></disk></devices></domain>`) {
		t.Fatal("explicit zero read burst fields were marked")
	}
	if missingDiskReadBurstBytes(`<domain><devices><disk type="file" device="cdrom"><target dev="sda"/></disk></devices></domain>`) {
		t.Fatal("optical drive without data disks was marked")
	}
	if missingDiskReadBurstBytes(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without disks was marked")
	}
	if missingDiskReadBurstBytes("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingDiskReadBurstBytes("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskReadBurstBytes(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskReadBurstBytes": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskreadburstbytes", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘读突发吞吐", "iotune", "read_bytes_sec_max", "read_bytes_sec_max_length", "短时读突发", "不改磁盘", "data-tip", "没有写明磁盘突发吞吐", "没有写明磁盘读吞吐上限"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskreadburstbytes", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已同时写明磁盘读突发吞吐") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
