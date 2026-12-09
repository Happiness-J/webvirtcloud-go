package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutEncryptionSecret(t *testing.T) {
	if disksWithoutEncryptionSecret(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a disk was marked")
	}
	missing := disksWithoutEncryptionSecret(`<domain><devices><disk type="file" device="disk"><source file="/images/secret.qcow2"></source><target dev="vda"></target><encryption format="luks"></encryption></disk></devices></domain>`)
	if len(missing) != 1 || missing[0].Target != "vda" || missing[0].Source != "/images/secret.qcow2" {
		t.Fatal("encrypted disk without a secret was not marked")
	}
	blank := disksWithoutEncryptionSecret(`<domain><devices><disk device="lun"><source dev="/dev/secret"></source><target dev="sda"></target><encryption><secret type="  " uuid="  "></secret></encryption></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "sda" || blank[0].Source != "/dev/secret" {
		t.Fatal("blank secret was not marked")
	}
	if disksWithoutEncryptionSecret(`<domain><devices><disk device="disk"><source file="/images/plain.qcow2"></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("disk without encryption was marked")
	}
	for _, xmlText := range []string{
		`<domain><devices><disk device="disk"><target dev="vda"></target><encryption format="luks"><secret type="passphrase"></secret></encryption></disk></devices></domain>`,
		`<domain><devices><disk device="disk"><target dev="vda"></target><encryption><secret uuid="11111111-2222-3333-4444-555555555555"></secret></encryption></disk></devices></domain>`,
	} {
		if disksWithoutEncryptionSecret(xmlText) != nil {
			t.Fatalf("named secret was marked: %s", xmlText)
		}
	}
	if disksWithoutEncryptionSecret(`<domain><devices><disk device="cdrom"><target dev="sda"></target><encryption></encryption></disk></devices></domain>`) != nil {
		t.Fatal("optical disk was marked")
	}
	if disksWithoutEncryptionSecret(`<domain><devices><disk device="floppy"><target dev="fda"></target><encryption></encryption></disk></devices></domain>`) != nil {
		t.Fatal("floppy was marked")
	}
	mixed := disksWithoutEncryptionSecret(`<domain><devices><disk device="disk"><target dev="vda"></target><encryption format="luks"><secret type="passphrase" uuid="11111111-2222-3333-4444-555555555555"></secret></encryption></disk><disk device="disk"><source file="/images/secret.qcow2"></source><target dev="vdb"></target><encryption format="qcow"></encryption></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "vdb" || mixed[0].Source != "/images/secret.qcow2" {
		t.Fatal("one missing secret among named secrets was not marked")
	}
	if disksWithoutEncryptionSecret("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if disksWithoutEncryptionSecret("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskEncryptionSecret(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskEncryptionSecrets": []missingDiskEncryptionSecret{{Target: "vda", Source: "/images/secret.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskencryptionsecret", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"磁盘没有写明镜像密钥", "secret", "不改磁盘", "data-tip", "磁盘没有写明加密格式", "vda", "/images/secret.qcow2", "未写目标", "光驱不参与"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskencryptionsecret", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些数据盘填写了 encryption，但没有填写 secret") {
		t.Fatal("empty data rendered the missing notice")
	}
}
