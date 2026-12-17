package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutBackendDomain(t *testing.T) {
	if disksWithoutBackendDomain(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("no disks")
	}
	if disksWithoutBackendDomain(`<domain><devices><disk device="disk"><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("omitted backenddomain")
	}
	if disksWithoutBackendDomain(`<domain><devices><disk device="disk"><target dev="vda" dpofua=""></target></disk></devices></domain>`) != nil {
		t.Fatal("force access is not a backend domain")
	}
	if disksWithoutBackendDomain(`<domain><devices><disk device="cdrom"><backenddomain name=""></backenddomain><target dev="sda"></target></disk></devices></domain>`) != nil {
		t.Fatal("optical disk")
	}
	got := disksWithoutBackendDomain(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"></source><backenddomain name=""></backenddomain><target dev="vda"></target></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" {
		t.Fatalf("empty: %+v", got)
	}
	blank := disksWithoutBackendDomain(`<domain><devices><disk device="lun"><source dev="/dev/vdb"></source><backenddomain name="  "></backenddomain><target dev="vdb"></target></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "vdb" || blank[0].Source != "/dev/vdb" {
		t.Fatalf("blank: %+v", blank)
	}
	missing := disksWithoutBackendDomain(`<domain><devices><disk device="floppy"><source name="pool/vol"></source><backenddomain></backenddomain><target dev="fda"></target></disk></devices></domain>`)
	if len(missing) != 1 || missing[0].Target != "fda" || missing[0].Source != "pool/vol" {
		t.Fatalf("omitted name: %+v", missing)
	}
	untyped := disksWithoutBackendDomain(`<domain><devices><disk><backenddomain name=""></backenddomain><target dev="vdc"></target></disk></devices></domain>`)
	if len(untyped) != 1 || untyped[0].Target != "vdc" {
		t.Fatalf("omitted kind: %+v", untyped)
	}
	nested := disksWithoutBackendDomain(`<domain><devices><disk device="disk"><source file="/images/data.qcow2"></source><target dev="vda"><backenddomain name=""></backenddomain></target></disk><disk device="disk"><backenddomain name="guest/helper"></backenddomain><target dev="vdb"></target></disk></devices></domain>`)
	if nested != nil {
		t.Fatalf("nested or named: %+v", nested)
	}
	outside := disksWithoutBackendDomain(`<domain><disk device="disk"><backenddomain name=""></backenddomain><target dev="vda"></target></disk><devices></devices></domain>`)
	if outside != nil {
		t.Fatalf("outside devices: %+v", outside)
	}
	otherDevice := disksWithoutBackendDomain(`<domain><devices><interface type="bridge"><backenddomain name=""></backenddomain></interface><disk device="disk"><backenddomain name="guest/helper"></backenddomain><target dev="vda"></target></disk></devices></domain>`)
	if otherDevice != nil {
		t.Fatalf("other device: %+v", otherDevice)
	}
	for _, value := range []string{"guest/helper", " helper ", "a"} {
		if disksWithoutBackendDomain(`<domain><devices><disk device="disk"><backenddomain name="`+value+`"></backenddomain><target dev="vda"></target></disk></devices></domain>`) != nil {
			t.Fatalf("named %q", value)
		}
	}
	mixed := disksWithoutBackendDomain(`<domain><devices><disk device="disk"><backenddomain name="guest/helper"></backenddomain><target dev="vda"></target></disk><disk device="cdrom"><backenddomain name=""></backenddomain><target dev="sda"></target></disk><disk device="disk"><source file="/images/data.qcow2"></source><backenddomain name=""></backenddomain><target dev="vdb" dpofua="on"></target></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "vdb" || mixed[0].Source != "/images/data.qcow2" {
		t.Fatalf("mixed: %+v", mixed)
	}
	if disksWithoutBackendDomain("<not") != nil {
		t.Fatal("broken xml")
	}
	if disksWithoutBackendDomain("  ") != nil {
		t.Fatal("blank definition")
	}
}

func TestVMDetailRendersMissingDiskBackendDomain(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskBackendDomains": []missingDiskBackendDomain{{Target: "vda", Source: "/images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskbackenddomain", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘后端域", "backenddomain", "不显示名称", "不改磁盘", "data-tip", "没有写明磁盘强制访问", "vda", "/images/web.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "name=") || strings.Contains(body, "guest/helper") {
		t.Fatal("notice showed a backend domain name")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskbackenddomain", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些数据盘已填写 backenddomain") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 backenddomain，没有数据盘，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
