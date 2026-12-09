package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithoutDriver(t *testing.T) {
	if nicsWithoutDriver(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an interface was marked")
	}
	missing := nicsWithoutDriver(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:51"></mac><model type="virtio"></model><target dev="vnet0"></target></interface></devices></domain>`)
	if len(missing) != 1 || missing[0].Label != "52:54:00:00:00:51" {
		t.Fatal("interface without a driver was not marked")
	}
	blank := nicsWithoutDriver(`<domain><devices><interface type="network"><driver name="  "></driver><model type="e1000e"></model></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatal("blank driver was not marked")
	}
	kindOnly := nicsWithoutDriver(`<domain><devices><interface type="user"></interface></devices></domain>`)
	if len(kindOnly) != 1 || kindOnly[0].Label != "user" {
		t.Fatal("interface without mac or model was not marked")
	}
	unnamed := nicsWithoutDriver(`<domain><devices><interface></interface></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatal("interface without any label was not marked")
	}
	if nicsWithoutDriver(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:51"></mac><model type="virtio"></model><driver name="vhost"></driver></interface></devices></domain>`) != nil {
		t.Fatal("named driver was marked")
	}
	mixed := nicsWithoutDriver(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:51"></mac><driver name="vhost"></driver></interface><interface type="network"><mac address="52:54:00:00:00:52"></mac><model type="virtio"></model></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "52:54:00:00:00:52" {
		t.Fatal("one missing driver among named drivers was not marked")
	}
	if nicsWithoutDriver("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if nicsWithoutDriver("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingNICDriver(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingNICDriver": []missingNICDriver{{Label: "52:54:00:00:00:51"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnicdriver", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡驱动", "driver", "不改网卡", "data-tip", "没有写明网卡型号", "52:54:00:00:00:51", "未写标识"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnicdriver", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些网卡没有填写 driver name") {
		t.Fatal("empty data rendered the missing notice")
	}
}
