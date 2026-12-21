package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"webvirtcloud-go/internal/id"
)

func TestDeleteHostRejectsRunningJobAndAllowsFinishedJob(t *testing.T) {
	db := newTestStore(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	user := createTestUser(t, db, "admin")
	host := createTestHost(t, db)
	if err := db.GrantHostAccess(ctx, user.ID, host.ID); err != nil {
		t.Fatal(err)
	}
	jobID := id.New("job")
	if err := db.EnqueueJob(ctx, Job{
		ID: jobID, UserID: user.ID, HostID: host.ID, Kind: "host-test", Label: "test", Tool: "virsh",
		ArgsJSON: `["version"]`, ReadOnly: true, TimeoutSeconds: 30,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ClaimJob(ctx, "worker-host-delete"); err != nil {
		t.Fatal(err)
	}
	if err := db.DeleteHost(ctx, host.ID); !errors.Is(err, ErrHostHasActiveJobs) {
		t.Fatalf("DeleteHost while job is running = %v, want ErrHostHasActiveJobs", err)
	}
	if _, err := db.GetHost(ctx, host.ID); err != nil {
		t.Fatalf("host disappeared while a job was running: %v", err)
	}
	grants, err := db.ListHostAccess(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(grants) != 1 || grants[0].HostID != host.ID {
		t.Fatalf("host grant changed during protected delete: %#v", grants)
	}
	if finished, err := db.FinishJob(ctx, jobID, "worker-host-delete", "succeeded", "ok", ""); err != nil || !finished {
		t.Fatalf("FinishJob = %v, %v", finished, err)
	}
	if err := db.DeleteHost(ctx, host.ID); err != nil {
		t.Fatalf("DeleteHost after the job finished = %v", err)
	}
	if _, err := db.GetHost(ctx, host.ID); !IsNotFound(err) {
		t.Fatalf("deleted host lookup = %v", err)
	}
	grants, err = db.ListHostAccess(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(grants) != 0 {
		t.Fatalf("host grants survived deletion: %#v", grants)
	}
}
