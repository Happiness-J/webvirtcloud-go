package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithoutType(t *testing.T) {
	if nicsWithoutType(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a NIC was marked")
	}
	got := nicsWithoutType(`<domain><devices><interface><mac address="52:54:00:00:00:01"/><model type="virtio"/><driver name="vhost"/><bandwidth><inbound average="1024"/><outbound average="1024"/></bandwidth></interface></devices></domain>`)
	if len(got) != 1 || got[0].MAC != "52:54:00:00:00:01" {
		t.Fatalf("backend and bandwidth without type: %+v", got)
	}
	unknown := nicsWithoutType(`<domain><devices><interface type="other"><mac address="52:54:00:00:00:02"/></interface></devices></domain>`)
	if len(unknown) != 1 || unknown[0].MAC != "52:54:00:00:00:02" {
		t.Fatalf("unknown type: %+v", unknown)
	}
	for _, kind := range []string{"bridge", "network", "direct", "user", "vhostuser"} {
		if nicsWithoutType(`<domain><devices><interface type="`+kind+`"><mac address="52:54:00:00:00:03"/></interface></devices></domain>`) != nil {
			t.Fatalf("%s was marked", kind)
		}
	}
	mixed := nicsWithoutType(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:04"/></interface><interface><mac address="52:54:00:00:00:05"/></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].MAC != "52:54:00:00:00:05" {
		t.Fatalf("mixed NICs: %+v", mixed)
	}
	if nicsWithoutType("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if nicsWithoutType("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingNICType(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingNICType": []missingNICType{{MAC: "52:54:00:00:00:01"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnictype", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡连接类型", "interface", "type", "不改网卡", "data-tip", "网卡仍走模拟后端", "52:54:00:00:00:01"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnictype", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些网卡没有把 type") {
		t.Fatal("empty data rendered the missing notice")
	}
}
