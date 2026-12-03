package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithoutBandwidthAverage(t *testing.T) {
	if nicsWithoutBandwidthAverage(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without NICs was marked")
	}
	if nicsWithoutBandwidthAverage(`<domain><devices><interface type="network"><mac address="52:54:00:00:00:01"/><mtu size="1500"/></interface></devices></domain>`) == nil {
		t.Fatal("MTU without bandwidth was not marked")
	}
	if nicsWithoutBandwidthAverage(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:02"/><bandwidth><inbound average="1024"/></bandwidth></interface></devices></domain>`) == nil {
		t.Fatal("inbound only was not marked")
	}
	if nicsWithoutBandwidthAverage(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:03"/><bandwidth><outbound average="2048"/></bandwidth></interface></devices></domain>`) == nil {
		t.Fatal("outbound only was not marked")
	}
	if nicsWithoutBandwidthAverage(`<domain><devices><interface type="network"><mac address="52:54:00:00:00:04"/><bandwidth><inbound average="  "/><outbound average="2048"/></bandwidth></interface></devices></domain>`) == nil {
		t.Fatal("blank inbound average was not marked")
	}
	got := nicsWithoutBandwidthAverage(`<domain><devices><interface type="network"><mac address="52:54:00:00:00:05"/><bandwidth><inbound average="1024"/><outbound average="2048"/></bandwidth></interface><interface type="bridge"><mac address="52:54:00:00:00:06"/></interface></devices></domain>`)
	if len(got) != 1 || got[0].MAC != "52:54:00:00:00:06" {
		t.Fatalf("mixed NICs: %+v", got)
	}
	if nicsWithoutBandwidthAverage("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if nicsWithoutBandwidthAverage("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingNICBandwidth(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingBandwidthNICs": []missingBandwidthNIC{{MAC: "52:54:00:00:00:01"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnicbandwidth", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡带宽上限", "bandwidth", "inbound", "outbound", "average", "不改网卡", "data-tip", "网卡没有设置 MTU", "网卡没有写明主机侧 MTU", "52:54:00:00:00:01"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnicbandwidth", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些网卡没有同时填写") {
		t.Fatal("empty data rendered the missing notice")
	}
}
