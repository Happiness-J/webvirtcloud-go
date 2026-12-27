package web

import (
	"os"
	"strings"
	"testing"
)

func TestVMTransferArgsRejectsUnsafePaths(t *testing.T) {
	if _, err := exportArgs("web-01", "relative"); err == nil {
		t.Fatal("relative export directory accepted")
	}
	if _, err := exportArgs("web-01", "/var/lib/libvirt/exports/../etc"); err == nil {
		t.Fatal("export traversal accepted")
	}
	if _, err := importArgs("/var/lib/libvirt/exports", "web/01"); err == nil {
		t.Fatal("import name with a slash accepted")
	}
	args, err := exportArgs("web-01", "/var/lib/libvirt/exports")
	if err != nil || strings.Join(args, " ") != "dumpxml --inactive web-01" {
		t.Fatalf("export = %#v err=%v", args, err)
	}
	args, err = importArgs("/var/lib/libvirt/exports", "web-01")
	if err != nil || strings.Join(args, " ") != "define /var/lib/libvirt/exports/web-01.xml" {
		t.Fatalf("import = %#v err=%v", args, err)
	}
}

func TestInspectImportXML(t *testing.T) {
	good := `<domain type="kvm"><name>web-01</name><devices><disk type="file"><source file="/var/lib/libvirt/images/web.qcow2"/></disk></devices></domain>`
	if err := inspectImportXML(good, "web-01"); err != nil {
		t.Fatal(err)
	}
	if err := inspectImportXML(good, "other"); err == nil {
		t.Fatal("mismatched domain name accepted")
	}
	cases := []string{
		`<domain><name>web-01</name><qemu:commandline xmlns:qemu="http://libvirt.org/schemas/domain/qemu/1.0"><qemu:arg value="-display"/></qemu:commandline></domain>`,
		`<!DOCTYPE domain [<!ENTITY xxe SYSTEM "file:///etc/hostname">]><domain><name>web-01</name></domain>`,
		`<domain><name>web-01</name><devices><graphics type="vnc" passwd="secret"/></devices></domain>`,
		`<domain><name>web-01</name><devices><graphics type="spice" password="secret"/></devices></domain>`,
		`<domain><name>other</name></domain>`,
		`<domain></domain>`,
		`not-xml`,

		`<domain type="kvm"><name>web-01</name></domain><domain type="kvm"><name>evil</name></domain>`,
		`<domain type="kvm"><name> web-01</name></domain>`,
		`<domain type="kvm"><name>web-01</name><devices><tpm><backend><encryption secret="11111111-1111-1111-1111-111111111111"/></backend></tpm></devices></domain>`,
	}
	for _, raw := range cases {
		if err := inspectImportXML(raw, "web-01"); err == nil {
			t.Fatalf("accepted unsafe xml: %s", raw)
		}
	}
}

func TestRedactExportXMLDropsSecrets(t *testing.T) {
	raw := `<domain type="kvm"><name>web-01</name><devices><graphics type="vnc" port="5901" passwd="do-not-keep" passwdValidTo="2030-01-01T00:00:00"/></devices></domain>`
	got, err := redactExportXML(raw)
	if err != nil {
		t.Fatal(err)
	}
	lower := strings.ToLower(got)
	if strings.Contains(lower, "passwd") || strings.Contains(got, "do-not-keep") || !strings.Contains(got, `type="vnc"`) {
		t.Fatalf("redacted = %s", got)
	}
	secretXML := `<domain type="kvm"><name>web-01</name><devices><tpm><backend><encryption secret="11111111-1111-1111-1111-111111111111"/></backend></tpm><disk><source><auth username="ceph"><secret type="ceph" uuid="11111111-1111-1111-1111-111111111111"/></auth></source></disk></devices></domain>`
	got, err = redactExportXML(secretXML)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToLower(got), "secret") || strings.Contains(got, "11111111") {
		t.Fatalf("secret reference kept: %s", got)
	}
	nested := `<domain type="kvm"><name>web-01</name><devices><disk><source><auth username="ceph"><secret type="ceph" uuid="11111111-1111-1111-1111-111111111111"><usage/></secret></auth></source></disk></devices></domain>`
	got, err = redactExportXML(nested)
	if err != nil || strings.Contains(got, "usage") || strings.Contains(got, "11111111") || !strings.Contains(got, `username="ceph"`) {
		t.Fatalf("nested secret = %s err=%v", got, err)
	}
	if _, err := redactExportXML(""); err == nil {
		t.Fatal("empty export accepted")
	}
}

func TestTransferFileStaysInDirectory(t *testing.T) {
	dir := t.TempDir()
	path, err := transferXMLPath(dir, "web-01")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`<domain type="kvm"><name>web-01</name></domain>`), 0o600); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(body), "<name>web-01</name>") {
		t.Fatal(err)
	}
	if _, err := transferXMLPath(dir, ".."); err == nil {
		t.Fatal("parent name accepted")
	}
}
