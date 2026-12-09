package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutEncryptionFormat(t *testing.T) {
	if disksWithoutEncryptionFormat(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a disk was marked")
	}
	missing := disksWithoutEncryptionFormat(`<domain><devices><disk type="file" device="disk"><source file="/images/secret.qcow2"></source><target dev="vda"></target><encryption></encryption></disk></devices></domain>`)
	if len(missing) != 1 || missing[0].Target != "vda" || missing[0].Source != "/images/secret.qcow2" {
		t.Fatal("encrypted disk without a format was not marked")
	}
	blank := disksWithoutEncryptionFormat(`<domain><devices><disk device="lun"><source dev="/dev/secret"></source><target dev="sda"></target><encryption format="  "></encryption></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "sda" || blank[0].Source != "/dev/secret" {
		t.Fatal("blank encryption format was not marked")
	}
	other := disksWithoutEncryptionFormat(`<domain><devices><disk device="floppy"><source name="pool/secret"></source><target dev="fda"></target><encryption format="aes"></encryption></disk></devices></domain>`)
	if len(other) != 1 || other[0].Target != "fda" || other[0].Source != "pool/secret" {
		t.Fatal("unknown encryption format was not marked")
	}
	if disksWithoutEncryptionFormat(`<domain><devices><disk device="disk"><source file="/images/plain.qcow2"></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("disk without encryption was marked")
	}
	for _, format := range []string{"luks", "qcow", " LUKS ", "Qcow"} {
		xmlText := `<domain><devices><disk device="disk"><target dev="vda"></target><encryption format="` + format + `"></encryption></disk></devices></domain>`
		if disksWithoutEncryptionFormat(xmlText) != nil {
			t.Fatalf("known encryption format %q was marked", format)
		}
	}
	if disksWithoutEncryptionFormat(`<domain><devices><disk device="cdrom"><target dev="sda"></target><encryption></encryption></disk></devices></domain>`) != nil {
		t.Fatal("optical disk was marked")
	}
	mixed := disksWithoutEncryptionFormat(`<domain><devices><disk device="disk"><target dev="vda"></target><encryption format="luks"></encryption></disk><disk device="disk"><source file="/images/secret.qcow2"></source><target dev="vdb"></target><encryption format="other"></encryption></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "vdb" || mixed[0].Source != "/images/secret.qcow2" {
		t.Fatal("one unknown format among known formats was not marked")
	}
	if disksWithoutEncryptionFormat("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if disksWithoutEncryptionFormat("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskEncryptionFormat(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskEncryptionFormats": []missingDiskEncryptionFormat{{Target: "vda", Source: "/images/secret.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskencryptionformat", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"磁盘没有写明加密格式", "luks", "qcow", "不改磁盘", "data-tip", "没有写明磁盘格式", "vda", "/images/secret.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskencryptionformat", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些数据盘填写了 encryption") {
		t.Fatal("empty data rendered the missing notice")
	}
}
