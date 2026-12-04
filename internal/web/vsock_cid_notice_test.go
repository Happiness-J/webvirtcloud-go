package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVSocksWithoutCID(t *testing.T) {
	if vsocksWithoutCID(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a vsock was marked")
	}
	if !vsocksWithoutCID(`<domain><devices><vsock model="virtio"></vsock></devices></domain>`) {
		t.Fatal("vsock without a cid was not marked")
	}
	if !vsocksWithoutCID(`<domain><devices><vsock><cid auto="maybe"></cid></vsock></devices></domain>`) {
		t.Fatal("unknown auto value was not marked")
	}
	if vsocksWithoutCID(`<domain><devices><vsock><cid address="3"></cid></vsock></devices></domain>`) {
		t.Fatal("cid address was marked")
	}
	if vsocksWithoutCID(`<domain><devices><vsock><cid auto="yes"></cid></vsock></devices></domain>`) {
		t.Fatal("cid auto yes was marked")
	}
	if vsocksWithoutCID(`<domain><devices><vsock><cid auto="no" address="4"></cid></vsock></devices></domain>`) {
		t.Fatal("cid auto no with address was marked")
	}
	if !vsocksWithoutCID(`<domain><devices><vsock><cid address="3"></cid></vsock><vsock model="virtio"></vsock></devices></domain>`) {
		t.Fatal("one vsock without a cid was not marked")
	}
	if vsocksWithoutCID(`<domain><devices><channel type="unix"><target type="virtio" name="org.qemu.guest_agent.0"></target></channel></devices></domain>`) {
		t.Fatal("virtio channel without a vsock was marked")
	}
	if vsocksWithoutCID("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if vsocksWithoutCID("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingVsockCID(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingVsockCID": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvsockcid", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明客户机套接字标识", "vsock", "cid", "不改设备", "data-tip", "没有 virtio 串口通道"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvsockcid", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有 vsock") {
		t.Fatal("empty data rendered the missing notice")
	}
}
