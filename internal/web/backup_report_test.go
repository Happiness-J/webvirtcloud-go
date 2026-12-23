package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

func TestDrillChecksumIsShownInFull(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	digest := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Host": store.Host{ID: "host"}, "VM": "web", "Video": videoDevice{}, "MaxMemoryBytes": uint64(1024), "Balloon": balloonView{},
		"Detail": libvirt.DomainDetail{Domain: libvirt.Domain{Name: "web", State: "shut off"}},
		"Boot":   bootInventory{},
		"Drills": []store.BackupDrill{{Checksum: digest, Result: "passed", TargetKind: "local", Note: "核对"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	if !strings.Contains(body, digest) {
		t.Fatal("drill row truncated the system digest")
	}
	if strings.Contains(body, digest[:12]+"…") {
		t.Fatal("drill row still shortens the digest")
	}
}

func TestBuildBackupReport(t *testing.T) {
	report := buildBackupReport([]libvirt.Backup{{Name: "base"}, {Name: "next", Parent: "base"}}, []store.BackupDrill{{Result: "passed", TargetKind: "local", Checksum: "0123456789abcdef"}}, store.BackupPolicy{TargetKind: "nfs", TargetRef: "nas:/export"})
	if report.Chain != "检查点链完整" || report.Checkpoint != "next，父检查点 base" || report.Target != "NFS · nas:/export" {
		t.Fatalf("report = %#v", report)
	}
}

func TestBuildBackupReportShowsLocalSchedule(t *testing.T) {
	report := buildBackupReport(nil, nil, store.BackupPolicy{TargetKind: "local", IntervalHours: 1, RetainCount: 1})
	if report.Target != "本机检查点 · 每 1 小时 · 保留 1 份" || report.Checkpoint != "没有检查点" {
		t.Fatalf("report = %#v", report)
	}
}
