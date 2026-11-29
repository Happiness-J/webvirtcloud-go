package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestUntunedDisksKeepsDisksWithoutLimits(t *testing.T) {
	xmlText := `<domain><devices>
		<disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vdb"/></disk>
		<disk type="file" device="disk"><source file="/images/limited.qcow2"/><target dev="vdc"/><iotune><read_bytes_sec>1048576</read_bytes_sec></iotune></disk>
		<disk type="file" device="disk"><source file="/images/iops.qcow2"/><target dev="vdd"/><iotune><write_iops_sec>1000</write_iops_sec></iotune></disk>
		<disk type="file" device="cdrom"><source file="/images/install.iso"/><target dev="sda"/></disk>
	</devices></domain>`
	got := untunedDisks(xmlText)
	if len(got) != 1 || got[0].Target != "vdb" || got[0].Source != "/images/data.qcow2" {
		t.Fatalf("untuned = %#v", got)
	}
	if untunedDisks("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
}

func TestVMDetailRendersUntunedDisks(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"UntunedDisks": []untunedDisk{{Target: "vdb", Source: "/images/data.qcow2"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "untuneddisks", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有限速", "vdb", "/images/data.qcow2", "不设置限速"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s", want)
		}
	}
}
