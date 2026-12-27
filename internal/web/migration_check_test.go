package web

import (
	"testing"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/secret"
	"webvirtcloud-go/internal/store"
)

func TestCheckMigrationBlocksLocalDisk(t *testing.T) {
	got := checkMigration(true, true, false, false, []libvirt.BlockDevice{{Device: "disk", Source: "/var/lib/libvirt/images/web.qcow2"}})
	if got.OK || len(got.Reasons) != 1 || got.Reasons[0] != "没有发现共享存储磁盘，本地 qcow2 或 ISO 不能直接在线迁移" {
		t.Fatalf("check = %#v", got)
	}
}

func TestCheckMigrationAcceptsSharedDisk(t *testing.T) {
	got := checkMigration(true, true, false, false, []libvirt.BlockDevice{{Device: "disk", Source: "nfs.example:/export/web.qcow2"}})
	if !got.OK {
		t.Fatalf("check = %#v", got)
	}
}

func TestSharedDiskSourceRejectsLocalAndAmbiguousPaths(t *testing.T) {
	rejected := []string{
		"",
		"-",
		"/var/lib/libvirt/images/web.qcow2",
		"/mnt/nfs/web.qcow2",
		"/dev/sda",
		"/dev/disk/by-id/../sda",
		"nfs.example:export/web.qcow2",
		"nfs.example:/export/../secret.qcow2",
		"http://files.example/web.qcow2",
		"nbd://files.example/web.qcow2 extra",
		"://export/web.qcow2",
	}
	for _, source := range rejected {
		if sharedDiskSource(source) {
			t.Fatalf("sharedDiskSource(%q) = true", source)
		}
	}
	accepted := []string{
		"nfs.example:/export/web.qcow2",
		"rbd:pool/web",
		"iscsi:iqn.2026-12.example:disk",
		"gluster://store.example/vol/web.qcow2",
		"/dev/disk/by-id/scsi-0QEMU",
		"/dev/mapper/vg-shared",
		"/dev/rbd/pool/web",
	}
	for _, source := range accepted {
		if !sharedDiskSource(source) {
			t.Fatalf("sharedDiskSource(%q) = false", source)
		}
	}
}

func TestCheckMigrationKeepsDistinctBlockers(t *testing.T) {
	got := checkMigration(false, false, true, false, []libvirt.BlockDevice{{Device: "cdrom", Source: "nfs.example:/export/boot.iso"}})
	if got.OK || len(got.Reasons) != 4 {
		t.Fatalf("check = %#v", got)
	}
	if got.Reasons[0] != "源主机最近一次探活不可达" || got.Reasons[1] != "没有可达的其他目标主机" {
		t.Fatalf("reasons = %#v", got.Reasons)
	}
	if got.Reasons[2] != "源主机或目标主机已有活动写任务，迁移前需要避开锁冲突" {
		t.Fatalf("lock reason = %q", got.Reasons[2])
	}
}

func TestMigrationTargetMatchesRegisteredURI(t *testing.T) {
	cipher, err := secret.New([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	seal := func(id, uri string) string {
		t.Helper()
		sealed, err := cipher.SealFor("host:"+id, uri)
		if err != nil {
			t.Fatal(err)
		}
		return sealed
	}
	hosts := []store.Host{
		{ID: "source", Name: "source", URICiphertext: seal("source", "qemu+ssh://source.example/system"), Enabled: true},
		{ID: "beta", Name: "beta", URICiphertext: seal("beta", "qemu+ssh://beta.example/system"), Enabled: true},
		{ID: "maint", Name: "maint", URICiphertext: seal("maint", "qemu+tls://maint.example/system"), Enabled: true, Maintenance: true},
		{ID: "local", Name: "local", URICiphertext: seal("local", "qemu:///system"), Enabled: true},
	}
	if got := migrationTargetHostID(cipher, hosts, map[string]store.HostHealth{"beta": {HostID: "beta", Reachable: true}, "maint": {HostID: "maint", Reachable: true}}, "source", "qemu+ssh://beta.example/system"); got != "beta" {
		t.Fatalf("target = %q", got)
	}
	if got := migrationTargetHostID(cipher, hosts, map[string]store.HostHealth{"beta": {HostID: "beta", Reachable: true}, "maint": {HostID: "maint", Reachable: true}}, "source", "qemu+ssh://user@BETA.example/system"); got != "beta" {
		t.Fatalf("normalized target = %q", got)
	}
	if got := migrationTargetHostID(cipher, hosts, map[string]store.HostHealth{"beta": {HostID: "beta", Reachable: true}, "maint": {HostID: "maint", Reachable: true}}, "source", "qemu+ssh://user@beta.example:22/system"); got != "invalid-migration-target" {
		t.Fatalf("different port matched %q", got)
	}
	if got := migrationTargetHostID(cipher, hosts, map[string]store.HostHealth{"beta": {HostID: "beta", Reachable: true}, "maint": {HostID: "maint", Reachable: true}}, "source", ""); got != "beta" {
		t.Fatalf("empty target = %q", got)
	}
	for _, raw := range []string{"qemu+ssh://missing.example/system", "qemu+tcp://beta.example/system", "qemu+ssh://beta.example/system?x=1", "qemu+ssh://beta.example/system extra"} {
		if got := migrationTargetHostID(cipher, hosts, map[string]store.HostHealth{"beta": {HostID: "beta", Reachable: true}, "maint": {HostID: "maint", Reachable: true}}, "source", raw); got != "invalid-migration-target" {
			t.Fatalf("target %q matched %q", raw, got)
		}
	}
	if got := migrationTargetHostID(cipher, hosts, map[string]store.HostHealth{"beta": {HostID: "beta", Reachable: true}, "maint": {HostID: "maint", Reachable: true}}, "source", "qemu+tls://maint.example/system"); got != "maint" {
		t.Fatalf("maintenance target = %q", got)
	}
	if eligibleMigrationTarget(hosts[2], store.HostHealth{HostID: "maint", Reachable: true}) {
		t.Fatal("maintenance host was eligible")
	}
	if !eligibleMigrationTarget(hosts[1], store.HostHealth{HostID: "beta", Reachable: true}) {
		t.Fatal("reachable enabled host was rejected")
	}
	if eligibleMigrationTarget(hosts[1], store.HostHealth{HostID: "other", Reachable: true}) {
		t.Fatal("stale health row was accepted")
	}
}

func TestBatchMigrateRejectsBandwidthAndTLSOutsideSingleVMPath(t *testing.T) {
	args, destructive, err := batchArgs("migrate", "web", "", "qemu+tls://beta.example/system")
	if err != nil || !destructive || len(args) != 4 || args[2] != "--live" || args[3] != "qemu+tls://beta.example/system" {
		t.Fatalf("args=%#v destructive=%v err=%v", args, destructive, err)
	}
	if _, _, err := batchArgs("migrate", "web", "", "qemu+ssh://beta.example/system extra"); err == nil {
		t.Fatal("batch migrate accepted a target with extra text")
	}
}
