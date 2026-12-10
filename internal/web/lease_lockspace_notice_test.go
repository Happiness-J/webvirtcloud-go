package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestLeasesWithoutLockspace(t *testing.T) {
	if leasesWithoutLockspace(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a lease was marked")
	}
	if leasesWithoutLockspace(`<domain><devices><disk type="file" device="disk"><serial>DISK-A</serial><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("disk without a lease was marked")
	}
	missing := leasesWithoutLockspace(`<domain><devices><lease><key>disk-a</key></lease></devices></domain>`)
	if len(missing) != 1 || missing[0].Key != "disk-a" {
		t.Fatalf("lease without a lockspace was not marked: %#v", missing)
	}
	blank := leasesWithoutLockspace(`<domain><devices><lease><lockspace>  </lockspace><key>disk-b</key></lease></devices></domain>`)
	if len(blank) != 1 || blank[0].Key != "disk-b" {
		t.Fatal("blank lockspace was not marked")
	}
	unnamed := leasesWithoutLockspace(`<domain><devices><lease></lease></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Key != "" {
		t.Fatal("lease without a key or lockspace was not marked")
	}
	if leasesWithoutLockspace(`<domain><devices><lease><lockspace>sanlock</lockspace></lease></devices></domain>`) != nil {
		t.Fatal("lease with a lockspace and no key was marked")
	}
	if leasesWithoutLockspace(`<domain><devices><lease><lockspace>sanlock</lockspace><key>disk-a</key></lease></devices></domain>`) != nil {
		t.Fatal("lease with a lockspace was marked")
	}
	mixed := leasesWithoutLockspace(`<domain><devices><lease><lockspace>sanlock</lockspace><key>disk-a</key></lease><lease><key>disk-c</key></lease></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Key != "disk-c" {
		t.Fatal("one blank lockspace among named leases was not marked")
	}
	if leasesWithoutLockspace("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if leasesWithoutLockspace("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingLeaseLockspace(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingLeaseLockspaces": []missingLeaseLockspace{{Key: "disk-a"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingleaselockspace", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明设备租约锁空间", "lockspace", "不改租约", "data-tip", "没有写明磁盘租约", "disk-a", "未写键"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingleaselockspace", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些设备租约没有填写 lockspace") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "锁空间已填写，没有设备租约，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
