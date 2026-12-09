package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithoutBackend(t *testing.T) {
	if nicsWithoutBackend(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an interface was marked")
	}
	missing := nicsWithoutBackend(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"></mac><model type="virtio"></model><driver name="vhost"></driver></interface></devices></domain>`)
	if len(missing) != 1 || missing[0].Label != "52:54:00:00:00:71" {
		t.Fatal("interface without a backend was not marked")
	}
	blank := nicsWithoutBackend(`<domain><devices><interface type="network"><backend type="  "></backend><model type="e1000e"></model></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatal("blank backend was not marked")
	}
	kindOnly := nicsWithoutBackend(`<domain><devices><interface type="user"></interface></devices></domain>`)
	if len(kindOnly) != 1 || kindOnly[0].Label != "user" {
		t.Fatal("interface without mac or model was not marked")
	}
	unnamed := nicsWithoutBackend(`<domain><devices><interface></interface></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatal("interface without any label was not marked")
	}
	if nicsWithoutBackend(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"></mac><model type="virtio"></model><driver name="vhost"></driver><backend type="passt"></backend></interface></devices></domain>`) != nil {
		t.Fatal("named backend was marked")
	}
	mixed := nicsWithoutBackend(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"></mac><backend type="passt"></backend></interface><interface type="network"><mac address="52:54:00:00:00:72"></mac><model type="virtio"></model></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "52:54:00:00:00:72" {
		t.Fatal("one missing backend among named backends was not marked")
	}
	if nicsWithoutBackend("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if nicsWithoutBackend("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingNICBackend(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingNICBackend": []missingNICBackend{{Label: "52:54:00:00:00:71"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnicbackend", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡后端", "backend", "不改网卡", "data-tip", "没有写明网卡驱动", "52:54:00:00:00:71", "未写标识"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnicbackend", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些网卡没有填写 backend type") {
		t.Fatal("empty data rendered the missing notice")
	}
}
