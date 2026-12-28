package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"webvirtcloud-go/internal/id"
	"webvirtcloud-go/internal/store"
)

func (w *Worker) enqueueDueVMSchedules(ctx context.Context) {
	if err := w.store.EnsureSystemUser(ctx, store.User{ID: "system:schedule", Username: "system:schedule", PasswordHash: "disabled", Role: "operator"}); err != nil {
		w.log.Warn("ensure schedule user", "error", err)
		return
	}
	items, err := w.store.ListDueVMSchedules(ctx, time.Now())
	if err != nil {
		w.log.Warn("list vm schedules", "error", err)
		return
	}
	for _, item := range items {
		// Name and dedupe key come from the recorded due instant. A late tick
		// or a second tick in the same second must not create another snapshot
		// under a new name, and a retry after enqueue succeeded stays deduped.
		due := item.NextRunAt
		if due.IsZero() {
			due = time.Now()
		}
		args, label, kind := scheduleJob(item, due)
		raw, err := json.Marshal(args)
		if err != nil {
			w.log.Warn("encode vm schedule", "schedule", item.ID, "error", err)
			continue
		}
		job := store.Job{ID: id.New("job"), UserID: "system:schedule", HostID: item.HostID, Kind: kind, Label: label, Tool: "virsh", ArgsJSON: string(raw), TimeoutSeconds: 900, DedupeKey: "schedule:" + item.ID + ":" + due.UTC().Format(time.RFC3339Nano)}
		if err := w.store.EnqueueJob(ctx, job); err != nil {
			w.log.Warn("enqueue vm schedule", "schedule", item.ID, "error", err)
			continue
		}
		// Advance only after a job exists. A failed enqueue must stay due.
		// Disabled rows are rejected inside the same update.
		if err := w.store.MarkVMScheduleRun(ctx, item.ID, nextScheduleRun(item, time.Now())); err != nil {
			w.log.Warn("advance vm schedule", "schedule", item.ID, "error", err)
		}
	}
}

// nextScheduleRun moves one interval forward from the recorded due time.
// Anchoring on the wall clock skips a missed window and can double-fire
// when the worker ticks twice inside the same second.
func nextScheduleRun(item store.VMSchedule, now time.Time) time.Time {
	next := item.NextRunAt
	if next.IsZero() || next.After(now) {
		next = now
	}
	step := time.Duration(item.IntervalHours) * time.Hour
	for !next.After(now) {
		next = next.Add(step)
	}
	return next
}

func scheduleJob(item store.VMSchedule, due time.Time) ([]string, string, string) {
	switch item.Kind {
	case "snapshot":
		name := fmt.Sprintf("auto-%s", due.UTC().Format("20060102-150405"))
		return []string{"snapshot-create-as", item.VMName, name}, fmt.Sprintf("定时快照 %s · 保留 %d", item.VMName, item.RetainCount), "vm-action"
	default:
		return []string{item.PowerAction, item.VMName}, "定时电源 " + item.VMName, "vm-action"
	}
}
