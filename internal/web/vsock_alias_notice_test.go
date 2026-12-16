package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVSocksWithoutAlias(t *testing.T) {
	if vsocksWithoutAlias(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a vsock was marked")
	}
	if vsocksWithoutAlias(`<domain><devices><vsock model="virtio"><cid address="3"></cid></vsock></devices></domain>`) != nil {
		t.Fatal("omitted alias was marked")
	}
	for _, value := range []string{"vsock0", "ua-vsock", "sock.0", "sock_1"} {
		if vsocksWithoutAlias(`<domain><devices><vsock model="virtio"><alias name="`+value+`"></alias></vsock></devices></domain>`) != nil {
			t.Fatalf("usable alias %q was marked", value)
		}
	}
	blank := vsocksWithoutAlias(`<domain><devices><vsock model="virtio"><alias name=""></alias></vsock></devices></domain>`)
	if len(blank) != 1 {
		t.Fatalf("blank alias = %+v", blank)
	}
	missingName := vsocksWithoutAlias(`<domain><devices><vsock model="virtio"><alias></alias></vsock></devices></domain>`)
	if len(missingName) != 1 {
		t.Fatalf("missing alias name = %+v", missingName)
	}
	padded := vsocksWithoutAlias(`<domain><devices><vsock model="virtio"><alias name=" sock0 "></alias></vsock></devices></domain>`)
	if len(padded) != 1 {
		t.Fatalf("padded alias = %+v", padded)
	}
	spaced := vsocksWithoutAlias(`<domain><devices><vsock model="virtio"><alias name="sock 0"></alias></vsock></devices></domain>`)
	if len(spaced) != 1 {
		t.Fatalf("spaced alias = %+v", spaced)
	}
	slash := vsocksWithoutAlias(`<domain><devices><vsock model="virtio"><alias name="sock/0"></alias></vsock></devices></domain>`)
	if len(slash) != 1 {
		t.Fatalf("slash alias = %+v", slash)
	}
	mixed := vsocksWithoutAlias(`<domain><devices><vsock model="virtio"><alias name="vsock0"></alias></vsock><vsock model="virtio"><alias name=""></alias></vsock><vsock model="virtio"></vsock></devices></domain>`)
	if len(mixed) != 1 {
		t.Fatalf("mixed = %+v", mixed)
	}
	if vsocksWithoutAlias(`<domain><devices><vsock model="other"><cid address="3"></cid></vsock></devices></domain>`) != nil {
		t.Fatal("model was treated as an alias")
	}
	if vsocksWithoutAlias(`<domain><devices><vsock model="virtio"><cid><alias name=""></alias></cid></vsock></devices></domain>`) != nil {
		t.Fatal("nested alias was treated as the device alias")
	}
	if vsocksWithoutAlias(`<domain><devices><channel type="unix"><alias name=""></alias><target type="virtio" name="org.qemu.guest_agent.0"/></channel></devices></domain>`) != nil {
		t.Fatal("channel was marked as a vsock")
	}
	if vsocksWithoutAlias(`<domain><vsock model="virtio"><alias name=""></alias></vsock></domain>`) != nil {
		t.Fatal("vsock outside devices was marked")
	}
	if vsocksWithoutAlias("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if vsocksWithoutAlias("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingVsockAlias(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingVsockAliases": []missingVsockAlias{{}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvsockalias", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明客户机套接字别名", "alias", "不改设备", "data-tip", "没有写明客户机套接字型号", "未写可用别名"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"ua-secret", "sock/0", "name=\""} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered an alias via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvsockalias", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些客户机套接字已填写 alias") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "客户机套接字别名已由字母、数字、下划线、连字符或点组成，没有填写 alias，没有 vsock，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
