package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithoutMTUSize(t *testing.T) {
	if nicsWithoutMTUSize(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an interface was marked")
	}
	if nicsWithoutMTUSize(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:01"/><model type="virtio"/></interface></devices></domain>`) != nil {
		t.Fatal("omitted mtu was marked")
	}
	blank := nicsWithoutMTUSize(`<domain><devices><interface type="network"><mac address="52:54:00:00:00:02"/><mtu/></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].MAC != "52:54:00:00:00:02" {
		t.Fatalf("empty size: %+v", blank)
	}
	empty := nicsWithoutMTUSize(`<domain><devices><interface type="network"><mac address="52:54:00:00:00:03"/><mtu size=""/></interface></devices></domain>`)
	if len(empty) != 1 || empty[0].MAC != "52:54:00:00:00:03" {
		t.Fatalf("blank size: %+v", empty)
	}
	padded := nicsWithoutMTUSize(`<domain><devices><interface type="bridge"><mtu size="  "/></interface></devices></domain>`)
	if len(padded) != 1 || padded[0].MAC != "" {
		t.Fatalf("padded blank: %+v", padded)
	}
	zero := nicsWithoutMTUSize(`<domain><devices><interface type="user"><mac address="52:54:00:00:00:04"/><mtu size="0"/></interface></devices></domain>`)
	if len(zero) != 1 || zero[0].MAC != "52:54:00:00:00:04" {
		t.Fatalf("zero: %+v", zero)
	}
	bad := nicsWithoutMTUSize(`<domain><devices><interface type="direct"><mac address="52:54:00:00:00:05"/><mtu size="fast"/></interface></devices></domain>`)
	if len(bad) != 1 || bad[0].MAC != "52:54:00:00:00:05" {
		t.Fatalf("non-integer: %+v", bad)
	}
	negative := nicsWithoutMTUSize(`<domain><devices><interface type="bridge"><mtu size="-1"/></interface></devices></domain>`)
	if len(negative) != 1 {
		t.Fatalf("negative: %+v", negative)
	}
	for _, value := range []string{"1", "1500", " 9000 "} {
		if nicsWithoutMTUSize(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:06"/><model type="virtio"/><mtu size="`+value+`"/></interface></devices></domain>`) != nil {
			t.Fatalf("positive size %q was marked", value)
		}
	}
	mixed := nicsWithoutMTUSize(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:07"/><mtu size="1500"/></interface><interface type="network"><mac address="52:54:00:00:00:08"/><mtu size="jumbo"/></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].MAC != "52:54:00:00:00:08" {
		t.Fatalf("mixed: %+v", mixed)
	}
	if nicsWithoutMTUSize(`<domain><devices><interface type="bridge"><model type="other"/></interface></devices></domain>`) != nil {
		t.Fatal("unknown model without mtu was marked")
	}
	if nicsWithoutMTUSize("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if nicsWithoutMTUSize("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingNICMTU(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingNICMTU": []missingNICMTU{{MAC: "52:54:00:11:22:33"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnicmtu", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡 MTU", "mtu", "size", "正整数", "不改网卡", "data-tip", "没有写明网卡型号", "52:54:00:11:22:33", "未写 MAC"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnicmtu", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "MTU 已写明") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
