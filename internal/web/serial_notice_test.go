package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingVirtioSerialSkipsGuestChannel(t *testing.T) {
	withChannel := `<domain><devices>
		<serial type="pty"><target type="isa-serial" port="0"/></serial>
		<channel type="unix">
			<target type="virtio" name="org.qemu.guest_agent.0"/>
		</channel>
	</devices></domain>`
	if missingVirtioSerial(withChannel) != nil {
		t.Fatal("a virtio guest channel was marked")
	}
	named := `<domain><devices><channel type="spicevmc"><target type="virtio" name="org.qemu.guest_agent.0"/></channel></devices></domain>`
	if missingVirtioSerial(named) != nil {
		t.Fatal("a named guest agent channel was marked")
	}
	isaOnly := `<domain><devices><serial type="pty"><target type="isa-serial" port="0"/></serial></devices></domain>`
	if missingVirtioSerial(isaOnly) == nil {
		t.Fatal("an ISA serial port was treated as a virtio channel")
	}
	spice := `<domain><devices><channel type="spicevmc"><target type="virtio" name="com.redhat.spice.0"/></channel></devices></domain>`
	if missingVirtioSerial(spice) != nil {
		t.Fatal("a virtio target channel was marked")
	}
	if missingVirtioSerial(`<domain><devices></devices></domain>`) == nil {
		t.Fatal("a definition without a channel was not marked")
	}
	if missingVirtioSerial("<not") != nil {
		t.Fatal("invalid XML was marked")
	}
	if missingVirtioSerial("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingVirtioSerial(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingSerial": &virtioSerialNotice{},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingserial", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有 virtio 串口通道", "不添加通道", "客户机代理"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingserial", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已有 virtio 串口通道") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
