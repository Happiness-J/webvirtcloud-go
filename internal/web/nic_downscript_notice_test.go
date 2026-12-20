package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithoutDownscript(t *testing.T) {
	for _, xmlText := range []string{
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:a1"/><model type="virtio"/><downscript path="/usr/lib/libvirt/down"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:a1"/><downscript path=" /usr/lib/libvirt/down "/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:a1"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><backenddomain name="guest/helper"/></interface></devices></domain>`,
		`<domain><devices><interface type="ethernet"><script path=""/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><source><downscript path=""/></source></interface></devices></domain>`,
		`<domain><devices><disk device="disk"><downscript path=""></downscript><target dev="vda"></target></disk></devices></domain>`,
		`<domain><devices></devices></domain>`,
		`  `,
	} {
		if nicsWithoutDownscript(xmlText) != nil {
			t.Fatalf("named or omitted downscript was marked: %s", xmlText)
		}
	}
	mac := nicsWithoutDownscript(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:a1"/><model type="virtio"/><downscript path=""/></interface></devices></domain>`)
	if len(mac) != 1 || mac[0].Label != "52:54:00:00:00:a1" {
		t.Fatalf("empty path was not marked: %#v", mac)
	}
	blank := nicsWithoutDownscript(`<domain><devices><interface type="network"><downscript path="   "/><model type="e1000e"/></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatalf("blank path was not marked: %#v", blank)
	}
	kind := nicsWithoutDownscript(`<domain><devices><interface type="user"><downscript></downscript></interface></devices></domain>`)
	if len(kind) != 1 || kind[0].Label != "user" {
		t.Fatalf("omitted path without mac or model was not marked: %#v", kind)
	}
	mixed := nicsWithoutDownscript(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:a1"/><downscript path="/usr/lib/libvirt/down"/></interface><interface type="network"><mac address="52:54:00:00:00:a2"/><backenddomain name="guest/helper"/><downscript path=""/></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "52:54:00:00:00:a2" {
		t.Fatalf("one empty path among named scripts was not marked: %#v", mixed)
	}
	once := nicsWithoutDownscript(`<domain><devices><interface type="bridge"><downscript path=""/><downscript path="  "/></interface></devices></domain>`)
	if len(once) != 1 || once[0].Label != "bridge" {
		t.Fatalf("repeated empty paths were marked more than once: %#v", once)
	}
	if nicsWithoutDownscript(`<domain><devices><interface type="bridge"><downscript path=""`) != nil {
		t.Fatal("unreadable domain XML was marked")
	}
	if nicsWithoutDownscript(`<domain><downscript path=""/><devices><interface type="bridge"><downscript path="/usr/lib/libvirt/down"/></interface></devices></domain>`) != nil {
		t.Fatal("domain downscript was marked as a NIC")
	}
	if strings.Contains(strings.Join([]string{
		nicsWithoutDownscript(`<domain><devices><interface type="bridge"><downscript path="/usr/lib/libvirt/down extra"/><downscript path=""/></interface></devices></domain>`)[0].Label,
	}, ""), "/usr/lib") {
		t.Fatal("notice label showed a downscript path")
	}
}

func TestVMDetailRendersMissingNICDownscript(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingNICDownscripts": []missingNICDownscript{{Label: "52:54:00:00:00:a1"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnicdownscript", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡停止脚本", "downscript", "不显示路径", "不改网卡", "52:54:00:00:00:a1", "未写标识", "网卡后端域", "没有写明网卡脚本"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing NIC downscript notice missing %q in %s", want, body)
		}
	}
	if strings.Contains(body, "/usr/lib") || strings.Contains(body, "path=") {
		t.Fatalf("notice showed a downscript path: %s", body)
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnicdownscript", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "没有该元素") {
		t.Fatalf("empty missing NIC downscript notice missing quiet hint: %s", rendered.String())
	}
}
