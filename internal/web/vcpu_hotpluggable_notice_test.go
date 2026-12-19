package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidVCPUHotpluggable(t *testing.T) {
	for _, xmlText := range []string{
		`<domain><vcpus><vcpu hotpluggable="yes">0</vcpu></vcpus></domain>`,
		`<domain><vcpus><vcpu id="1" hotpluggable=" NO ">1</vcpu></vcpus></domain>`,
		`<domain><vcpus><vcpu id="0">0</vcpu></vcpus></domain>`,
		`<domain><vcpus><vcpu hotpluggable="yes">0</vcpu></vcpus><memory dumpCore="maybe">1048576</memory></domain>`,
		`<domain></domain>`,
		`  `,
	} {
		if invalidVCPUHotpluggable(xmlText) {
			t.Fatalf("usable or omitted hotpluggable was marked: %s", xmlText)
		}
	}
	for _, xmlText := range []string{
		`<domain><vcpus><vcpu hotpluggable="">0</vcpu></vcpus></domain>`,
		`<domain><vcpus><vcpu hotpluggable="   ">0</vcpu></vcpus></domain>`,
		`<domain><vcpus><vcpu hotpluggable="on">0</vcpu></vcpus></domain>`,
		`<domain><vcpus><vcpu hotpluggable="true">0</vcpu></vcpus></domain>`,
		`<domain><vcpus><vcpu hotpluggable="1">0</vcpu></vcpus></domain>`,
		`<domain><vcpus><vcpu hotpluggable="yes">0</vcpu><vcpu id="1" hotpluggable="maybe">1</vcpu></vcpus></domain>`,
	} {
		if !invalidVCPUHotpluggable(xmlText) {
			t.Fatalf("unusable hotpluggable was not marked: %s", xmlText)
		}
	}
	if invalidVCPUHotpluggable(`<domain><vcpus><vcpu hotpluggable="yes"`) {
		t.Fatal("unreadable domain XML is not marked")
	}
	if invalidVCPUHotpluggable(`<domain><cputune><vcpusched vcpus="0" hotpluggable="maybe"/></cputune></domain>`) {
		t.Fatal("hotpluggable outside vcpus vcpu is not marked")
	}
	if invalidVCPUHotpluggable(`<domain><vcpu hotpluggable="maybe">0</vcpu></domain>`) {
		t.Fatal("vcpu outside vcpus is not marked")
	}
}

func TestVMDetailRendersInvalidVCPUHotpluggable(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidVCPUHotpluggable": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidvcpphotpluggable", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明虚拟处理器可热插拔", "vcpus", "vcpu", "hotpluggable", "不是 yes 或 no", "不显示开关", "不改处理器", "data-tip", "没有写明内存核心转储"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "maybe") {
		t.Fatal("notice showed the switch or processor id as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidvcpphotpluggable", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已有 vcpu") && strings.Contains(rendered.String(), "但仍没有可用热插拔开关") {
		t.Fatal("empty data rendered the invalid notice")
	}
}
