package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutSSHIdentity(t *testing.T) {
	if disksWithoutSSHIdentity(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("empty devices")
	}
	if disksWithoutSSHIdentity(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/web.qcow2"><identity username="root" keyfile="/run/id"></identity></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("keyfile identity")
	}
	if disksWithoutSSHIdentity(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/web.qcow2"><identity username="root" agentsock="/run/agent"></identity></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("agentsock identity")
	}
	if disksWithoutSSHIdentity(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/web.qcow2"></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("omitted identity")
	}
	if disksWithoutSSHIdentity(`<domain><devices><disk type="network" device="cdrom"><source protocol="ssh" name="images/boot.iso"><identity username="" keyfile=""></identity></source><target dev="sda"></target></disk></devices></domain>`) != nil {
		t.Fatal("optical disk")
	}
	if disksWithoutSSHIdentity(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"><identity username="" keyfile=""></identity></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("file source")
	}
	got := disksWithoutSSHIdentity(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/web.qcow2"><identity username="" keyfile=""></identity></source><target dev="vda"></target></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "images/web.qcow2" {
		t.Fatalf("empty identity: %+v", got)
	}
	spaces := disksWithoutSSHIdentity(`<domain><devices><disk type="NETWORK" device="lun"><source protocol="SSH" name="pool/vol"><identity username="  " keyfile="  "></identity></source><target dev="vdb"></target></disk></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Target != "vdb" || spaces[0].Source != "pool/vol" {
		t.Fatalf("spaces: %+v", spaces)
	}
	http := disksWithoutSSHIdentity(`<domain><devices><disk type="network" device="disk"><source protocol="http" name="images/data.qcow2"><identity username="" keyfile=""></identity></source><target dev="vdc"></target></disk></devices></domain>`)
	if http != nil {
		t.Fatal("other protocol")
	}
	nbd := disksWithoutSSHIdentity(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/data.qcow2"><identity username="root" keyfile="/run/id"></identity></source><target dev="vdd"></target></disk></devices></domain>`)
	if nbd != nil {
		t.Fatal("nbd protocol")
	}
	trimmed := disksWithoutSSHIdentity(`<domain><devices><disk type=" network " device="disk"><source protocol=" ssh " name="images/ok.qcow2"><identity username="root" agentsock="/run/agent"></identity></source><target dev="vda"></target></disk></devices></domain>`)
	if trimmed != nil {
		t.Fatalf("trimmed protocol name: %+v", trimmed)
	}
	both := disksWithoutSSHIdentity(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/both.qcow2"><identity username="root" keyfile="/run/id" agentsock="/run/agent"></identity></source><target dev="vde"></target></disk></devices></domain>`)
	if len(both) != 1 || both[0].Target != "vde" {
		t.Fatalf("both paths: %+v", both)
	}
	neither := disksWithoutSSHIdentity(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/none.qcow2"><identity username="root"></identity></source><target dev="vdf"></target></disk></devices></domain>`)
	if len(neither) != 1 || neither[0].Target != "vdf" {
		t.Fatalf("neither path: %+v", neither)
	}
	relativeKey := disksWithoutSSHIdentity(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/rel.qcow2"><identity username="root" keyfile="id_ed25519"></identity></source><target dev="vdg"></target></disk></devices></domain>`)
	if len(relativeKey) != 1 || relativeKey[0].Target != "vdg" {
		t.Fatalf("relative keyfile: %+v", relativeKey)
	}
	relativeAgent := disksWithoutSSHIdentity(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/rel.qcow2"><identity username="root" agentsock="agent.sock"></identity></source><target dev="vdh"></target></disk></devices></domain>`)
	if len(relativeAgent) != 1 || relativeAgent[0].Target != "vdh" {
		t.Fatalf("relative agentsock: %+v", relativeAgent)
	}
	padded := disksWithoutSSHIdentity(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/pad.qcow2"><identity username="root" keyfile=" /run/id "></identity></source><target dev="vdi"></target></disk></devices></domain>`)
	if len(padded) != 1 || padded[0].Target != "vdi" {
		t.Fatalf("padded path: %+v", padded)
	}
	blankUser := disksWithoutSSHIdentity(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/user.qcow2"><identity username="" keyfile="/run/id"></identity></source><target dev="vdj"></target></disk></devices></domain>`)
	if len(blankUser) != 1 || blankUser[0].Target != "vdj" {
		t.Fatalf("blank username: %+v", blankUser)
	}
	badUser := disksWithoutSSHIdentity(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/user.qcow2"><identity username="root user" keyfile="/run/id"></identity></source><target dev="vdk"></target></disk></devices></domain>`)
	if len(badUser) != 1 || badUser[0].Target != "vdk" {
		t.Fatalf("username with space: %+v", badUser)
	}
	named := disksWithoutSSHIdentity(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/ok.qcow2"><identity username="libvirt+admin" keyfile="/run/id"></identity></source><target dev="vda"></target></disk></devices></domain>`)
	if named != nil {
		t.Fatal("letter digit plus hyphen underscore name")
	}
	untyped := disksWithoutSSHIdentity(`<domain><devices><disk device="disk"><source protocol="ssh" name="images/data.qcow2"><identity username="" keyfile=""></identity></source><target dev="vda"></target></disk></devices></domain>`)
	if untyped != nil {
		t.Fatal("omitted type is not a network disk")
	}
	missing := disksWithoutSSHIdentity(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/web.qcow2"><identity></identity></source><target dev="vda"></target></disk></devices></domain>`)
	if len(missing) != 1 || missing[0].Target != "vda" {
		t.Fatalf("omitted attributes: %+v", missing)
	}
	auth := disksWithoutSSHIdentity(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/ok.qcow2"></source><auth username="root"></auth><target dev="vda"></target></disk></devices></domain>`)
	if auth != nil {
		t.Fatal("disk auth is not ssh identity")
	}
	protocol := disksWithoutSSHIdentity(`<domain><devices><disk type="network" device="disk"><source protocol="" name="images/data.qcow2"><identity username="" keyfile=""></identity></source><target dev="vda"></target></disk></devices></domain>`)
	if protocol != nil {
		t.Fatal("blank protocol is not ssh")
	}
	nested := disksWithoutSSHIdentity(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/ok.qcow2"><identity username="root" keyfile="/run/id"><identity username="" keyfile=""></identity></identity></source><target dev="vda"></target></disk></devices></domain>`)
	if nested != nil {
		t.Fatal("nested identity")
	}
	outside := disksWithoutSSHIdentity(`<domain><disk type="network" device="disk"><source protocol="ssh" name="images/data.qcow2"><identity username="" keyfile=""></identity></source><target dev="vda"></target></disk><devices></devices></domain>`)
	if outside != nil {
		t.Fatal("disk outside devices")
	}
	other := disksWithoutSSHIdentity(`<domain><devices><filesystem><source protocol="ssh" name="share"><identity username="" keyfile=""></identity></source></filesystem><disk type="network" device="disk"><source protocol="ssh" name="images/ok.qcow2"><identity username="root" agentsock="/run/agent"></identity></source><target dev="vda"></target></disk></devices></domain>`)
	if other != nil {
		t.Fatal("filesystem identity")
	}
	backing := disksWithoutSSHIdentity(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/ok.qcow2"><identity username="root" keyfile="/run/id"></identity></source><backingStore><source protocol="ssh" name="images/base.qcow2"><identity username="" keyfile=""></identity></source></backingStore><target dev="vda"></target></disk></devices></domain>`)
	if backing != nil {
		t.Fatal("backing identity")
	}
	wrapped := disksWithoutSSHIdentity(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/web.qcow2"><hosts><identity username="" keyfile=""></identity></hosts></source><target dev="vda"></target></disk></devices></domain>`)
	if wrapped != nil {
		t.Fatal("wrapped identity is not a direct source child")
	}
	newline := disksWithoutSSHIdentity(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/web.qcow2"><identity username="root" keyfile="/run/id&#10;"></identity></source><target dev="vda"></target></disk></devices></domain>`)
	if len(newline) != 1 || newline[0].Target != "vda" {
		t.Fatalf("newline path: %+v", newline)
	}
	emptyKey := disksWithoutSSHIdentity(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/web.qcow2"><identity username="root" keyfile="" agentsock="/run/agent"></identity></source><target dev="vdl"></target></disk></devices></domain>`)
	if len(emptyKey) != 1 || emptyKey[0].Target != "vdl" {
		t.Fatalf("empty keyfile beside agentsock: %+v", emptyKey)
	}
	if disksWithoutSSHIdentity("<not") != nil {
		t.Fatal("unreadable")
	}
	if disksWithoutSSHIdentity("  ") != nil {
		t.Fatal("blank document")
	}
}

func TestVMDetailRendersMissingDiskSSHIdentity(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskSSHIdentities": []missingDiskSSHIdentity{{Target: "vda", Source: "images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisksshidentity", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘 SSH 身份", "identity", "不显示用户名和路径", "不改磁盘", "data-tip", "没有写明磁盘认证", "vda", "images/web.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "keyfile=") || strings.Contains(body, "agentsock=") || strings.Contains(body, "/run/") || strings.Contains(body, "username=") {
		t.Fatal("notice showed the identity")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisksshidentity", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 ssh 网络数据盘已填写 identity") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 identity，没有 ssh 网络数据盘，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
