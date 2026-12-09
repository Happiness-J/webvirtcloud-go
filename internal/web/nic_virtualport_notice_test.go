package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithoutVirtualPort(t *testing.T) {
	if nicsWithoutVirtualPort(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an interface was marked")
	}
	missing := nicsWithoutVirtualPort(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:61"></mac><model type="virtio"></model></interface></devices></domain>`)
	if len(missing) != 1 || missing[0].Label != "52:54:00:00:00:61" {
		t.Fatal("interface without a virtual port was not marked")
	}
	blank := nicsWithoutVirtualPort(`<domain><devices><interface type="network"><virtualport type="  "></virtualport><model type="e1000e"></model></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatal("blank virtual port was not marked")
	}
	kindOnly := nicsWithoutVirtualPort(`<domain><devices><interface type="direct"></interface></devices></domain>`)
	if len(kindOnly) != 1 || kindOnly[0].Label != "direct" {
		t.Fatal("interface without mac or model was not marked")
	}
	unnamed := nicsWithoutVirtualPort(`<domain><devices><interface></interface></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatal("interface without any label was not marked")
	}
	if nicsWithoutVirtualPort(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:61"></mac><model type="virtio"></model><virtualport type="openvswitch"></virtualport></interface></devices></domain>`) != nil {
		t.Fatal("named virtual port was marked")
	}
	mixed := nicsWithoutVirtualPort(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:61"></mac><virtualport type="openvswitch"></virtualport></interface><interface type="network"><mac address="52:54:00:00:00:62"></mac><model type="virtio"></model></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "52:54:00:00:00:62" {
		t.Fatal("one missing virtual port among named ports was not marked")
	}
	if nicsWithoutVirtualPort("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if nicsWithoutVirtualPort("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingNICVirtualPort(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingNICVirtualPort": []missingNICVirtualPort{{Label: "52:54:00:00:00:61"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnicvirtualport", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡虚拟端口", "virtualport", "不改网卡", "data-tip", "没有写明网卡连接类型", "52:54:00:00:00:61", "未写标识"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnicvirtualport", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些网卡没有填写 virtualport type") {
		t.Fatal("empty data rendered the missing notice")
	}
}
