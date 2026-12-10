package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestLeasesWithoutKey(t *testing.T) {
	if leasesWithoutKey(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a lease was marked")
	}
	if leasesWithoutKey(`<domain><devices><disk type="file" device="disk"><serial>DISK-A</serial><target dev="vda"/></disk></devices></domain>`) {
		t.Fatal("disk without a lease was marked")
	}
	if !leasesWithoutKey(`<domain><devices><lease><lockspace>sanlock</lockspace></lease></devices></domain>`) {
		t.Fatal("lease without a key was not marked")
	}
	if !leasesWithoutKey(`<domain><devices><lease><lockspace>sanlock</lockspace><key>  </key></lease></devices></domain>`) {
		t.Fatal("blank key was not marked")
	}
	if !leasesWithoutKey(`<domain><devices><lease></lease></devices></domain>`) {
		t.Fatal("lease without a key or lockspace was not marked")
	}
	if leasesWithoutKey(`<domain><devices><lease><key>disk-a</key></lease></devices></domain>`) {
		t.Fatal("lease with a key and no lockspace was marked")
	}
	if leasesWithoutKey(`<domain><devices><lease><lockspace>sanlock</lockspace><key>disk-a</key></lease></devices></domain>`) {
		t.Fatal("lease with a key was marked")
	}
	if !leasesWithoutKey(`<domain><devices><lease><lockspace>sanlock</lockspace><key>disk-a</key></lease><lease><lockspace>sanlock</lockspace></lease></devices></domain>`) {
		t.Fatal("one blank key among named leases was not marked")
	}
	if leasesWithoutKey("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if leasesWithoutKey("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingLeaseKey(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingLeaseKey": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingleasekey", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明设备租约键", "key", "不改租约", "data-tip", "没有写明磁盘租约", "租约键未写明"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"disk-a", "sanlock", "<code>"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a lease key value via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingleasekey", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "租约键未写明") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "租约键已填写，没有设备租约，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
