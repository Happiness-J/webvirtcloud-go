package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithInvalidSendBuffer(t *testing.T) {
	for _, xmlText := range []string{
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:b1"/><model type="virtio"/><tune><sndbuf>0</sndbuf></tune></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:b1"/><tune><sndbuf> 1600 </sndbuf></tune></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:b1"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><tune></tune></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><downscript path=""/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><source><tune><sndbuf></sndbuf></tune></source></interface></devices></domain>`,
		`<domain><devices><disk device="disk"><tune><sndbuf></sndbuf></tune><target dev="vda"></target></disk></devices></domain>`,
		`<domain><devices></devices></domain>`,
		`  `,
	} {
		if nicsWithInvalidSendBuffer(xmlText) != nil {
			t.Fatalf("usable or omitted send buffer was marked: %s", xmlText)
		}
	}
	mac := nicsWithInvalidSendBuffer(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:b1"/><model type="virtio"/><tune><sndbuf></sndbuf></tune></interface></devices></domain>`)
	if len(mac) != 1 || mac[0].Label != "52:54:00:00:00:b1" {
		t.Fatalf("empty send buffer was not marked: %#v", mac)
	}
	blank := nicsWithInvalidSendBuffer(`<domain><devices><interface type="network"><tune><sndbuf>   </sndbuf></tune><model type="e1000e"/></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatalf("blank send buffer was not marked: %#v", blank)
	}
	kind := nicsWithInvalidSendBuffer(`<domain><devices><interface type="user"><tune><sndbuf>-1</sndbuf></tune></interface></devices></domain>`)
	if len(kind) != 1 || kind[0].Label != "user" {
		t.Fatalf("negative send buffer without mac or model was not marked: %#v", kind)
	}
	text := nicsWithInvalidSendBuffer(`<domain><devices><interface type="bridge"><tune><sndbuf>16kb</sndbuf></tune></interface></devices></domain>`)
	if len(text) != 1 || text[0].Label != "bridge" {
		t.Fatalf("non-integer send buffer was not marked: %#v", text)
	}
	mixed := nicsWithInvalidSendBuffer(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:b1"/><tune><sndbuf>0</sndbuf></tune></interface><interface type="network"><mac address="52:54:00:00:00:b2"/><downscript path="/usr/lib/libvirt/down"/><tune><sndbuf>no</sndbuf></tune></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "52:54:00:00:00:b2" {
		t.Fatalf("one unusable send buffer among usable buffers was not marked: %#v", mixed)
	}
	once := nicsWithInvalidSendBuffer(`<domain><devices><interface type="bridge"><tune><sndbuf></sndbuf><sndbuf>  </sndbuf></tune></interface></devices></domain>`)
	if len(once) != 1 || once[0].Label != "bridge" {
		t.Fatalf("repeated empty send buffers were marked more than once: %#v", once)
	}
	if nicsWithInvalidSendBuffer(`<domain><devices><interface type="bridge"><tune><sndbuf>`) != nil {
		t.Fatal("unreadable domain XML was marked")
	}
	if nicsWithInvalidSendBuffer(`<domain><tune><sndbuf></sndbuf></tune><devices><interface type="bridge"><tune><sndbuf>0</sndbuf></tune></interface></devices></domain>`) != nil {
		t.Fatal("domain send buffer was marked as a NIC")
	}
	if strings.Contains(strings.Join([]string{
		nicsWithInvalidSendBuffer(`<domain><devices><interface type="bridge"><tune><sndbuf>1600 extra</sndbuf></tune></interface></devices></domain>`)[0].Label,
	}, ""), "1600") {
		t.Fatal("notice label showed a send buffer size")
	}
}

func TestVMDetailRendersInvalidNICSendBuffer(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidNICSendBuffers": []invalidNICSendBuffer{{Label: "52:54:00:00:00:b1"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnicsndbuf", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡发送缓冲", "sndbuf", "不显示数量", "不改网卡", "52:54:00:00:00:b1", "未写标识", "网卡停止脚本", "非负整数"} {
		if !strings.Contains(body, want) {
			t.Fatalf("invalid NIC send buffer notice missing %q in %s", want, body)
		}
	}
	if strings.Contains(body, "1600") || strings.Contains(body, "sndbuf>") {
		t.Fatalf("notice showed a send buffer size: %s", body)
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnicsndbuf", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "没有 sndbuf 元素") {
		t.Fatalf("empty invalid NIC send buffer notice missing quiet hint: %s", rendered.String())
	}
}
