package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutReadError(t *testing.T) {
	if disksWithoutReadError(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a disk was marked")
	}
	got := disksWithoutReadError(`<domain><devices><disk device="disk"><driver error_policy="enospace"/><source file="/images/web.qcow2"/><target dev="vda"/></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" {
		t.Fatalf("disk without a read error policy: %+v", got)
	}
	blank := disksWithoutReadError(`<domain><devices><disk device="disk"><driver rerror_policy="  "/><source dev="/dev/sdb"/><target dev="vdb"/></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "vdb" || blank[0].Source != "/dev/sdb" {
		t.Fatalf("blank policy: %+v", blank)
	}
	unknown := disksWithoutReadError(`<domain><devices><disk device="disk"><driver rerror_policy="other"/><target dev="vdc"/></disk></devices></domain>`)
	if len(unknown) != 1 || unknown[0].Target != "vdc" {
		t.Fatalf("unknown policy: %+v", unknown)
	}
	for _, policy := range []string{"stop", "report", "ignore"} {
		if disksWithoutReadError(`<domain><devices><disk device="disk"><driver rerror_policy="`+policy+`"/><target dev="vda"/></disk></devices></domain>`) != nil {
			t.Fatalf("%s was marked", policy)
		}
	}
	if disksWithoutReadError(`<domain><devices><disk device="cdrom"><target dev="sda"/></disk></devices></domain>`) != nil {
		t.Fatal("optical drive was marked")
	}
	if disksWithoutReadError(`<domain><devices><disk device="disk"><driver error_policy="stop"/><target dev="vda"/></disk><disk device="disk"><driver rerror_policy="report"/><target dev="vdb"/></disk></devices></domain>`) == nil {
		t.Fatal("one unset read policy among write policies was not marked")
	}
	if disksWithoutReadError("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if disksWithoutReadError("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskReadError(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskReadError": []missingDiskReadError{{Target: "vda", Source: "/images/web.qcow2"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskreaderror", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘读错误策略", "rerror_policy", "vda", "/images/web.qcow2", "不改磁盘", "data-tip", "磁盘写错误策略留空"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskreaderror", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些数据盘没有填写 rerror_policy") {
		t.Fatal("empty data rendered the missing notice")
	}
}
