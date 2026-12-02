package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingIOThreadPin(t *testing.T) {
	if !missingIOThreadPin(`<domain><cpu mode="host-passthrough" check="none"><topology sockets="1" dies="1" cores="2" threads="1"/></cpu></domain>`) {
		t.Fatal("guest without cputune was not marked")
	}
	if !missingIOThreadPin(`<domain><cputune><emulatorpin cpuset="2-3"/></cputune></domain>`) {
		t.Fatal("emulatorpin without iothreadpin was not marked")
	}
	if !missingIOThreadPin(`<domain><cputune><shares>1024</shares><vcpupin vcpu="0" cpuset="0-1"/></cputune><devices><disk type="file" device="disk"><driver name="qemu" type="qcow2" iothread="1"/><source file="/var/lib/libvirt/images/data.qcow2"/><target dev="vdb" bus="virtio"/></disk></devices></domain>`) {
		t.Fatal("disk iothread number without iothreadpin was not marked")
	}
	if !missingIOThreadPin(`<domain><cputune><iothreadpin/></cputune></domain>`) {
		t.Fatal("iothreadpin without iothread and cpuset was not marked")
	}
	if !missingIOThreadPin(`<domain><cputune><iothreadpin iothread="1"/></cputune></domain>`) {
		t.Fatal("iothreadpin without cpuset was not marked")
	}
	if !missingIOThreadPin(`<domain><cputune><iothreadpin cpuset="0-1"/></cputune></domain>`) {
		t.Fatal("iothreadpin without iothread id was not marked")
	}
	if !missingIOThreadPin(`<domain><cputune><iothreadpin iothread="  " cpuset="  "/></cputune></domain>`) {
		t.Fatal("blank iothreadpin attributes were not marked")
	}
	if missingIOThreadPin(`<domain><cputune><iothreadpin iothread="1" cpuset="2-3"/></cputune></domain>`) {
		t.Fatal("iothreadpin with id and cpuset was marked")
	}
	if missingIOThreadPin(`<domain><cputune><shares>2048</shares><emulatorpin cpuset="0"/><iothreadpin iothread="2" cpuset="1,3"/></cputune><devices><disk type="file" device="disk"><driver name="qemu" type="qcow2" iothread="2"/><target dev="vdb" bus="virtio"/></disk></devices></domain>`) {
		t.Fatal("iothreadpin beside emulatorpin and a numbered disk thread was marked")
	}
	if missingIOThreadPin("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingIOThreadPin("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingIOThreadPin(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingIOThreadPin": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingiothreadpin", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有绑定 IO 线程", "cputune", "iothreadpin", "任意核", "不改 CPU", "data-tip", "没有绑定仿真线程", "磁盘没有独立 IO 线程编号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingiothreadpin", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已绑定 IO 线程") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
