package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNoDedicatedIOThreadNeedsTwoDataDisks(t *testing.T) {
	shared := `<domain><devices>
		<disk type="file" device="disk"><target dev="vda"/><driver name="qemu" type="qcow2"/></disk>
		<disk type="file" device="disk"><target dev="vdb"/><driver name="qemu" type="qcow2"/></disk>
		<disk type="file" device="cdrom"><target dev="sda"/></disk>
	</devices></domain>`
	if !noDedicatedIOThread(shared) {
		t.Fatal("two data disks without an IO thread were not marked")
	}
	one := `<domain><devices><disk type="file" device="disk"><target dev="vda"/></disk></devices></domain>`
	if noDedicatedIOThread(one) {
		t.Fatal("a single data disk was marked")
	}
	mapped := `<domain><iothreads>1</iothreads><devices>
		<disk type="file" device="disk"><target dev="vda"/><driver iothread="1"/></disk>
		<disk type="file" device="disk"><target dev="vdb"/></disk>
	</devices></domain>`
	if noDedicatedIOThread(mapped) {
		t.Fatal("a domain with dedicated IO threads was marked")
	}
	pinned := `<domain><devices>
		<disk type="file" device="disk"><target dev="vda"/><driver iothread="2"/></disk>
		<disk type="file" device="disk"><target dev="vdb"/></disk>
	</devices></domain>`
	if noDedicatedIOThread(pinned) {
		t.Fatal("a disk mapped to an IO thread was marked")
	}
	if noDedicatedIOThread("<not") {
		t.Fatal("invalid XML was marked")
	}
}

func TestVMDetailRendersNoIOThread(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"NoIOThread": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "noiothread", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有 IO 线程", "两块及以上数据盘", "不添加线程"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s", want)
		}
	}
	page.Data = map[string]any{"NoIOThread": false}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "noiothread", page); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已有单独 IO 线程") {
		t.Fatal("clear state missing")
	}
}
