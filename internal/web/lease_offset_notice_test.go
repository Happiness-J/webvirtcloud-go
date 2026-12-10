package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestLeasesWithoutOffset(t *testing.T) {
	if leasesWithoutOffset(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a lease was marked")
	}
	if leasesWithoutOffset(`<domain><devices><disk type="file" device="disk"><lease><lockspace>sanlock</lockspace><key>disk-a</key></lease></disk></devices></domain>`) != nil {
		t.Fatal("disk lease was marked")
	}
	if leasesWithoutOffset(`<domain><devices><lease><lockspace>sanlock</lockspace><key>disk-a</key></lease></devices></domain>`) != nil {
		t.Fatal("lease without a target was marked")
	}
	if leasesWithoutOffset(`<domain><devices><lease><lockspace>sanlock</lockspace><key>disk-a</key><target path="/dev/sdb"/></lease></devices></domain>`) != nil {
		t.Fatal("target without offset was marked")
	}
	if got := leasesWithoutOffset(`<domain><devices><lease><lockspace>sanlock</lockspace><key>disk-a</key><target path="/dev/sdb" offset=""/></lease></devices></domain>`); len(got) != 1 || got[0].Key != "disk-a" {
		t.Fatalf("blank offset: %+v", got)
	}
	if got := leasesWithoutOffset(`<domain><devices><lease><key>disk-a</key><target offset="  "/></lease></devices></domain>`); len(got) != 1 || got[0].Key != "disk-a" {
		t.Fatalf("whitespace offset: %+v", got)
	}
	if got := leasesWithoutOffset(`<domain><devices><lease><target offset="-1"/></lease></devices></domain>`); len(got) != 1 || got[0].Key != "" {
		t.Fatalf("negative offset: %+v", got)
	}
	if got := leasesWithoutOffset(`<domain><devices><lease><target offset="1.5"/></lease></devices></domain>`); len(got) != 1 {
		t.Fatalf("fractional offset: %+v", got)
	}
	if got := leasesWithoutOffset(`<domain><devices><lease><target offset="abc"/></lease></devices></domain>`); len(got) != 1 {
		t.Fatalf("text offset: %+v", got)
	}
	if leasesWithoutOffset(`<domain><devices><lease><lockspace>sanlock</lockspace><key>disk-a</key><target offset="0"/></lease></devices></domain>`) != nil {
		t.Fatal("zero offset was marked")
	}
	if leasesWithoutOffset(`<domain><devices><lease><target offset=" 12 "/></lease></devices></domain>`) != nil {
		t.Fatal("positive offset was marked")
	}
	if got := leasesWithoutOffset(`<domain><devices><lease><key>disk-a</key><target offset="8"/></lease><lease><key>disk-b</key><target offset=""/></lease></devices></domain>`); len(got) != 1 || got[0].Key != "disk-b" {
		t.Fatalf("one blank offset among valid leases: %+v", got)
	}
	if leasesWithoutOffset("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if leasesWithoutOffset("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingLeaseOffset(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingLeaseOffsets": []missingLeaseOffset{{Key: "disk-a"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingleaseoffset", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明设备租约偏移", "offset", "不改租约", "data-tip", "没有写明磁盘租约", "disk-a", "未写键", "非负整数"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"/dev/sdb", "sanlock", "1.5"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a lease offset value via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingleaseoffset", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些设备租约已填写") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "租约偏移已填写，没有填写 offset 的设备租约，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
