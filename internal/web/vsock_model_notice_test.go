package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVSocksWithoutModel(t *testing.T) {
	if vsocksWithoutModel(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a vsock was marked")
	}
	if vsocksWithoutModel(`<domain><devices><vsock><cid address="3"></cid></vsock></devices></domain>`) != nil {
		t.Fatal("omitted model was marked")
	}
	for _, model := range []string{"virtio", "virtio-transitional", "virtio-non-transitional", " VIRTIO ", " virtio-transitional "} {
		if vsocksWithoutModel(`<domain><devices><vsock model="`+model+`"><cid auto="yes"></cid></vsock></devices></domain>`) != nil {
			t.Fatalf("known model %q was marked", model)
		}
	}
	blank := vsocksWithoutModel(`<domain><devices><vsock model=""><cid address="3"></cid></vsock></devices></domain>`)
	if len(blank) != 1 {
		t.Fatalf("blank model = %+v", blank)
	}
	spaces := vsocksWithoutModel(`<domain><devices><vsock model="  "></vsock></devices></domain>`)
	if len(spaces) != 1 {
		t.Fatalf("space-only model = %+v", spaces)
	}
	other := vsocksWithoutModel(`<domain><devices><vsock model="other"><cid address="3"></cid></vsock></devices></domain>`)
	if len(other) != 1 {
		t.Fatalf("other model = %+v", other)
	}
	mixed := vsocksWithoutModel(`<domain><devices><vsock model="virtio"><cid address="3"></cid></vsock><vsock model="default"></vsock><vsock><cid auto="no"></cid></vsock></devices></domain>`)
	if len(mixed) != 1 {
		t.Fatalf("mixed = %+v", mixed)
	}
	if vsocksWithoutModel(`<domain><devices><vsock><cid model="other" address="3"></cid></vsock></devices></domain>`) != nil {
		t.Fatal("cid model was treated as the vsock model")
	}
	if vsocksWithoutModel(`<domain><devices><vsock model="virtio"><address type="pci"></address></vsock></devices></domain>`) != nil {
		t.Fatal("address was treated as the model")
	}
	if vsocksWithoutModel(`<domain><devices><channel model="other"><target type="virtio" name="org.qemu.guest_agent.0"/></channel></devices></domain>`) != nil {
		t.Fatal("channel model was marked as a vsock")
	}
	if vsocksWithoutModel(`<domain><vsock model="other"><cid address="3"></cid></vsock></domain>`) != nil {
		t.Fatal("vsock outside devices was marked")
	}
	if vsocksWithoutModel("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if vsocksWithoutModel("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingVsockModel(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingVsockModels": []missingVsockModel{{}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvsockmodel", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明客户机套接字型号", "model", "virtio", "不改设备", "data-tip", "没有写明客户机套接字标识"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"other", "default", "model=\"bad\""} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a model value via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvsockmodel", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些客户机套接字已填写 model") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "客户机套接字型号已是 virtio、virtio-transitional 或 virtio-non-transitional，没有填写 model，没有 vsock，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
