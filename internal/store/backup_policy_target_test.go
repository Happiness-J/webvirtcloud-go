package store

import (
	"context"
	"testing"
	"time"
)

func TestSaveBackupPolicyRejectsUnusableNFSHost(t *testing.T) {
	db := newTestStore(t)
	ctx := context.Background()
	host := createTestHost(t, db)
	policy := BackupPolicy{
		HostID: host.ID, VMName: "wvc-rt-backup", IntervalHours: 24, RetainCount: 2,
		Enabled: true, NextRunAt: time.Now().Add(time.Hour),
		TargetKind: "nfs", TargetRef: "169.254.1.1:/exports/backups",
	}
	if err := db.SaveBackupPolicy(ctx, policy); err == nil {
		t.Fatal("link-local NFS backup host was stored")
	}
	if _, err := db.BackupPolicyForVM(ctx, host.ID, policy.VMName); err == nil {
		t.Fatal("rejected backup policy was stored")
	}
}
