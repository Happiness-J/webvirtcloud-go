package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"webvirtcloud-go/internal/command"
	"webvirtcloud-go/internal/id"
	"webvirtcloud-go/internal/libvirt"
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
		args, label, kind, err := scheduleJob(item, due)
		if err != nil {
			w.log.Warn("reject vm schedule", "schedule", item.ID, "error", err)
			continue
		}
		if skip, reason := w.scheduledPowerAlreadySatisfied(ctx, item); skip {
			w.log.Info("skip scheduled power", "schedule", item.ID, "vm", item.VMName, "reason", reason)
			if err := w.store.MarkVMScheduleRun(ctx, item.ID, nextScheduleRun(item, time.Now())); err != nil {
				w.log.Warn("advance skipped vm schedule", "schedule", item.ID, "error", err)
			}
			continue
		}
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

// scheduledPowerAlreadySatisfied reports whether a due start or shutdown
// would not change the guest. A start against a running domain, and a
// shutdown against one that is already off, must not become a failed job.
// An unreadable state is not skipped: the command still has to run.
func (w *Worker) scheduledPowerAlreadySatisfied(ctx context.Context, item store.VMSchedule) (bool, string) {
	if item.Kind != "power" || w.runner == nil || w.cipher == nil {
		return false, ""
	}
	if item.PowerAction != "start" && item.PowerAction != "shutdown" {
		return false, ""
	}
	if err := libvirt.ValidateName(item.VMName); err != nil {
		return false, ""
	}
	host, err := w.store.GetHost(ctx, item.HostID)
	if err != nil || !host.Enabled {
		return false, ""
	}
	uri, err := w.cipher.OpenFor("host:"+host.ID, host.URICiphertext)
	if err != nil {
		return false, ""
	}
	target, err := command.ResolveTarget(strings.TrimSpace(uri))
	if err != nil {
		return false, ""
	}
	state, err := readDomainState(ctx, w.runner, target, item.VMName)
	if err != nil {
		return false, ""
	}
	switch item.PowerAction {
	case "start":
		if !guestPoweredOff(state) && state != "shutdown" {
			return true, "虚拟机已是" + state + "，定时启动不会改变状态"
		}
	case "shutdown":
		if guestPoweredOff(state) {
			return true, "虚拟机已关机，定时关机不会改变状态"
		}
	}
	return false, ""
}

func scheduleJob(item store.VMSchedule, due time.Time) ([]string, string, string, error) {
	switch item.Kind {
	case "snapshot":
		name := fmt.Sprintf("auto-%s", due.UTC().Format("20060102-150405"))
		return []string{"snapshot-create-as", item.VMName, name}, fmt.Sprintf("定时快照 %s · 保留 %d", item.VMName, item.RetainCount), "vm-action", nil
	case "power":
		// A stored row can outlive the save-time check. Only the two actions
		// the scheduler is allowed to run may become a job.
		if item.PowerAction != "start" && item.PowerAction != "shutdown" {
			return nil, "", "", fmt.Errorf("电源动作无效")
		}
		return []string{item.PowerAction, item.VMName}, "定时电源 " + item.VMName, "vm-action", nil
	default:
		return nil, "", "", fmt.Errorf("定时任务类型无效")
	}
}

// pruneScheduledSnapshots keeps the newest retain automatic snapshots after
// a scheduled snapshot is created. Only the system schedule job, and only
// names produced by scheduleJob (auto-YYYYMMDD-HHMMSS), may delete. A manual
// snapshot is neither counted nor deleted, and creating one does not start
// retention. Children are removed before their parents. Retention failure
// is recorded on the successful create job instead of failing the snapshot
// that already exists.
func (w *Worker) pruneScheduledSnapshots(ctx context.Context, job *store.Job, target command.Target) string {
	// Only the scheduler's own create job may delete older automatic
	// snapshots. A manual snapshot-create-as, including one whose name
	// happens to look like auto-YYYYMMDD-HHMMSS, must not list or delete.
	if job.UserID != "system:schedule" || !strings.HasPrefix(job.DedupeKey, "schedule:") {
		return ""
	}
	vm := scheduledSnapshotVM(job.ArgsJSON)
	if vm == "" || !scheduledSnapshotName(snapshotArgName(job.ArgsJSON)) {
		return ""
	}
	schedule, err := w.store.VMScheduleForVM(ctx, job.HostID, vm, "snapshot")
	if err != nil {
		w.log.Warn("load snapshot schedule for retention", "job_id", job.ID, "error", err)
		return "快照已创建，但保留数量未能核对"
	}
	if schedule.VMName == "" || schedule.Kind != "snapshot" {
		return ""
	}
	listReq := target.Request("virsh", []string{"snapshot-list", vm, "--parent"}, "", true, 30*time.Second)
	listed, err := w.runner.Run(ctx, listReq)
	if err != nil {
		w.log.Warn("list snapshots for retention", "job_id", job.ID, "error", err)
		return "快照已创建，但保留数量未能核对"
	}
	extra := snapshotNamesToPrune(snapshotsFromTable(libvirt.ParseTable(listed.Stdout)), schedule.RetainCount)
	if len(extra) == 0 {
		return ""
	}
	var deleted []string
	for _, name := range extra {
		args := []string{"snapshot-delete", vm, name}
		if _, err := command.JobMinimumRole("vm-action", "virsh", args); err != nil {
			w.log.Warn("reject snapshot prune", "job_id", job.ID, "snapshot", name, "error", err)
			return snapshotPruneNote(deleted)
		}
		req := target.Request("virsh", args, "", false, 2*time.Minute)
		if _, err := w.runner.Run(ctx, req); err != nil {
			w.log.Warn("prune snapshot", "job_id", job.ID, "snapshot", name, "error", err)
			return snapshotPruneNote(deleted)
		}
		deleted = append(deleted, name)
	}
	return "已按保留数量删除旧自动快照 " + strings.Join(deleted, "、")
}

func snapshotPruneNote(deleted []string) string {
	if len(deleted) == 0 {
		return "快照已创建，但旧自动快照未能按保留数量删除"
	}
	return fmt.Sprintf("快照已创建，已删除 %s，其余旧自动快照未能删除", strings.Join(deleted, "、"))
}

func scheduledSnapshotVM(argsJSON string) string {
	args := snapshotCreateArgs(argsJSON)
	if args == nil {
		return ""
	}
	return args[1]
}

func snapshotArgName(argsJSON string) string {
	args := snapshotCreateArgs(argsJSON)
	if args == nil {
		return ""
	}
	return args[2]
}

func snapshotCreateArgs(argsJSON string) []string {
	var args []string
	if err := json.Unmarshal([]byte(argsJSON), &args); err != nil || len(args) < 3 || args[0] != "snapshot-create-as" {
		return nil
	}
	return args
}

func snapshotsFromTable(rows [][]string) []checkpointNode {
	out := make([]checkpointNode, 0, len(rows))
	for _, row := range rows {
		if len(row) == 0 || strings.TrimSpace(row[0]) == "" {
			continue
		}
		item := checkpointNode{Name: strings.TrimSpace(row[0])}
		if len(row) > 1 {
			item.Created = strings.TrimSpace(row[1])
		}
		// snapshot-list --parent is Name, Creation Time, State, Parent.
		if len(row) > 3 {
			parent := strings.TrimSpace(row[3])
			if parent != "-" && parent != "" {
				item.Parent = parent
			}
		}
		out = append(out, item)
	}
	return out
}

// snapshotNamesToPrune keeps the retain newest automatic snapshots. Manual
// snapshots stay, and they do not consume a retain slot. An empty or invalid
// retain keeps every snapshot.
func snapshotNamesToPrune(items []checkpointNode, retain int) []string {
	if retain < 1 {
		return nil
	}
	var automatic []checkpointNode
	for _, item := range items {
		if scheduledSnapshotName(item.Name) {
			automatic = append(automatic, item)
		}
	}
	return checkpointNamesToPrune(automatic, retain)
}

func scheduledSnapshotName(name string) bool {
	rest, ok := strings.CutPrefix(name, "auto-")
	if !ok || len(rest) != len("20060102-150405") {
		return false
	}
	stamp, err := time.Parse("20060102-150405", rest)
	return err == nil && stamp.UTC().Format("20060102-150405") == rest
}
