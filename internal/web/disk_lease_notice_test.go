package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestLeasesWithoutIdentity(t *testing.T) {
	if leasesWithoutIdentity(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a lease was marked")
	}
	if !leasesWithoutIdentity(`<domain><devices><lease></lease></devices></domain>`) {
		t.Fatal("lease without an identity was not marked")
	}
	if !leasesWithoutIdentity(`<domain><devices><lease><lockspace>sanlock</lockspace></lease></devices></domain>`) {
		t.Fatal("lease without a key was not marked")
	}
	if !leasesWithoutIdentity(`<domain><devices><lease><key>disk-a</key></lease></devices></domain>`) {
		t.Fatal("lease without a lockspace was not marked")
	}
	if !leasesWithoutIdentity(`<domain><devices><lease><lockspace>  </lockspace><key>disk-a</key></lease></devices></domain>`) {
		t.Fatal("blank lockspace was not marked")
	}
	if leasesWithoutIdentity(`<domain><devices><lease><lockspace>sanlock</lockspace><key>disk-a</key><target path="/var/lib/libvirt/images/leases/disk-a"/></lease></devices></domain>`) {
		t.Fatal("complete lease was marked")
	}
	if leasesWithoutIdentity(`<domain><devices><disk type="file" device="disk"><serial>DISK-A</serial><target dev="vda"/></disk></devices></domain>`) {
		t.Fatal("disk serial without a lease was marked")
	}
	if leasesWithoutIdentity("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if leasesWithoutIdentity("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskLease(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskLease": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisklease", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘租约", "lockspace", "key", "不改磁盘", "data-tip", "没有写明磁盘序列号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisklease", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有磁盘租约") {
		t.Fatal("empty data rendered the missing notice")
	}
}
