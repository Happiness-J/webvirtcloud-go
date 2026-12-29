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

func (w *Worker) enqueueDueBackups(ctx context.Context) {
	if err := w.store.EnsureSystemUser(ctx, store.User{ID: "system:backup", Username: "system:backup", PasswordHash: "disabled", Role: "operator"}); err != nil {
		w.log.Warn("ensure backup user", "error", err)
		return
	}
	policies, err := w.store.ListDueBackupPolicies(ctx, time.Now())
	if err != nil {
		w.log.Warn("list backup policies", "error", err)
		return
	}
	for _, policy := range policies {
		// A shut-off guest cannot take a checkpoint. Leave the policy due so
		// the next tick retries after the guest is running or paused. An
		// unreadable state is the same: queueing would fail and still advance.
		if !w.backupGuestReady(ctx, policy) {
			// A shut-off or unreadable guest cannot take a checkpoint. Record a
			// failed job for this due instant so the queue shows the miss. The
			// next run stays put and the same dedupe key blocks a second failure
			// until this window is still the one that is due.
			w.log.Warn("skip scheduled backup for inactive guest", "policy", policy.ID, "vm", policy.VMName)
			w.recordInactiveBackup(ctx, policy)
			continue
		}
		// Name and dedupe key come from the recorded due instant. A second tick
		// in the same second, or a retry after enqueue succeeded, must not create
		// another checkpoint under a new name.
		due := policy.NextRunAt
		if due.IsZero() {
			due = time.Now()
		}
		name := fmt.Sprintf("auto-%s", due.UTC().Format("20060102-150405"))
		args, err := json.Marshal(scheduledCheckpointArgs(policy.VMName, name))
		if err != nil {
			w.log.Warn("encode scheduled backup", "policy", policy.ID, "error", err)
			continue
		}
		dedupe := "backup:" + policy.ID + ":" + due.UTC().Format(time.RFC3339Nano)
		if existingID, exists, err := w.store.JobIDByDedupe(ctx, dedupe); err != nil {
			w.log.Warn("reuse skipped backup", "policy", policy.ID, "error", err)
			continue
		} else if exists {
			requeued, err := w.store.RequeueFinishedJob(ctx, existingID)
			if err != nil {
				w.log.Warn("reuse skipped backup", "policy", policy.ID, "error", err)
				continue
			}
			if !requeued {
				continue
			}
			if err := w.store.MarkBackupPolicyRun(ctx, policy.ID, nextBackupRun(policy, time.Now())); err != nil {
				w.log.Warn("advance backup policy", "policy", policy.ID, "error", err)
			}
			continue
		}
		job := store.Job{ID: id.New("job"), UserID: "system:backup", HostID: policy.HostID, Kind: "backup-policy", Label: "定时检查点 " + policy.VMName + backupTargetLabel(policy.TargetKind), Tool: "virsh", ArgsJSON: string(args), TimeoutSeconds: 1800, DedupeKey: dedupe}
		if err := w.store.EnqueueJob(ctx, job); err != nil {
			w.log.Warn("enqueue scheduled backup", "policy", policy.ID, "error", err)
			continue
		}
		// Advance from the recorded due time. Anchoring on the wall clock skips a
		// missed window and shifts the local hour after downtime. A disabled row
		// is rejected by the same update.
		if err := w.store.MarkBackupPolicyRun(ctx, policy.ID, nextBackupRun(policy, time.Now())); err != nil {
			w.log.Warn("advance backup policy", "policy", policy.ID, "error", err)
		}
	}
}

// recordInactiveBackup writes one failed backup job for a due policy whose
// guest is shut off or whose state could not be read. The policy stays due.
// A later tick in the same window finds the same dedupe key and does not
// add another failure. Once the guest is running, the checkpoint job uses
// that same key, so the recorded miss is replaced by the real run.
func (w *Worker) recordInactiveBackup(ctx context.Context, policy store.BackupPolicy) {
	if w.store == nil || w.cipher == nil {
		return
	}
	due := policy.NextRunAt
	if due.IsZero() {
		due = time.Now()
	}
	state, known := w.backupGuestState(ctx, policy)
	message := inactiveBackupMessage(policy.VMName, state, known)
	name := fmt.Sprintf("auto-%s", due.UTC().Format("20060102-150405"))
	args, err := json.Marshal(scheduledCheckpointArgs(policy.VMName, name))
	if err != nil {
		w.log.Warn("encode skipped backup", "policy", policy.ID, "error", err)
		return
	}
	jobID := id.New("job")
	dedupe := "backup:" + policy.ID + ":" + due.UTC().Format(time.RFC3339Nano)
	if _, exists, err := w.store.JobIDByDedupe(ctx, dedupe); err != nil {
		w.log.Warn("lookup skipped backup", "policy", policy.ID, "error", err)
		return
	} else if exists {
		return
	}
	job := store.Job{
		ID: jobID, UserID: "system:backup", HostID: policy.HostID, Kind: "backup-policy",
		Label: "定时检查点 " + policy.VMName + backupTargetLabel(policy.TargetKind), Tool: "virsh",
		ArgsJSON: string(args), TimeoutSeconds: 1800, DedupeKey: dedupe,
	}
	if err := w.store.EnqueueJob(ctx, job); err != nil {
		if store.IsDuplicateJob(err) {
			return
		}
		w.log.Warn("record skipped backup", "policy", policy.ID, "error", err)
		return
	}
	if finished, err := w.store.FailQueuedJob(ctx, jobID, message); err != nil || !finished {
		w.log.Warn("finish skipped backup", "policy", policy.ID, "finished", finished, "error", err)
	}
}

func inactiveBackupMessage(vm, state string, known bool) string {
	if known && strings.TrimSpace(state) != "" {
		return fmt.Sprintf("定时检查点没有创建：虚拟机 %s 当前是%s，libvirt 不能在这个状态创建检查点。请先启动或恢复后再等下次到期。磁盘没有被修改。", vm, state)
	}
	return fmt.Sprintf("定时检查点没有创建：读不到虚拟机 %s 的状态，没有向 libvirt 提交检查点。请确认主机连接和虚拟机是否存在。磁盘没有被修改。", vm)
}

// nextBackupRun moves one interval forward from the recorded due time and
// keeps that instant's location. Anchoring on the wall clock skips a missed
// window and changes the local hour after downtime.
func nextBackupRun(policy store.BackupPolicy, now time.Time) time.Time {
	next := policy.NextRunAt
	if next.IsZero() || next.After(now) {
		next = now
	}
	step := time.Duration(policy.IntervalHours) * time.Hour
	if step <= 0 {
		step = time.Hour
	}
	for !next.After(now) {
		next = next.Add(step)
	}
	return next
}

// scheduledCheckpointArgs is the virsh invocation for one scheduled
// checkpoint. Retention is applied by the panel after the checkpoint exists:
// checkpoint-create-as does not accept --retain, so the old argument made
// every due backup fail before libvirt created anything.
func scheduledCheckpointArgs(vm, name string) []string {
	return []string{"checkpoint-create-as", vm, "--name", name}
}

// backupGuestReady reports whether a scheduled checkpoint can be created.
// Libvirt refuses checkpoint-create-as on a shut-off domain and leaves no
// bitmap. Running and paused are ready. A missing host, a disabled host, or
// a state that cannot be read is not ready, so the due time stays put.
func (w *Worker) backupGuestReady(ctx context.Context, policy store.BackupPolicy) bool {
	ready, ok := backupGuestActive(w.backupGuestState(ctx, policy))
	return ok && ready
}

func (w *Worker) backupGuestState(ctx context.Context, policy store.BackupPolicy) (string, bool) {
	if w.store == nil || w.cipher == nil || w.runner == nil {
		return "", false
	}
	host, err := w.store.GetHost(ctx, policy.HostID)
	if err != nil || !host.Enabled {
		return "", false
	}
	uri, err := w.cipher.OpenFor("host:"+host.ID, host.URICiphertext)
	if err != nil {
		return "", false
	}
	target, err := command.ResolveTarget(strings.TrimSpace(uri))
	if err != nil {
		return "", false
	}
	if err := libvirt.ValidateName(policy.VMName); err != nil {
		return "", false
	}
	probe, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	result, err := w.runner.Run(probe, target.Request("virsh", []string{"dominfo", policy.VMName}, "", true, 8*time.Second))
	if err != nil {
		return "", false
	}
	state := strings.TrimSpace(libvirt.CanonicalDomainInfo(libvirt.ParseKeyValue(result.Stdout))["State"])
	if state == "" {
		return "", false
	}
	return state, true
}

// backupGuestActive is true only for a running or paused guest. A shut-off,
// crashed, or still-stopping guest is known and inactive. An empty state was
// not read.
func backupGuestActive(state string, known bool) (bool, bool) {
	if !known {
		return false, false
	}
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "running", "paused":
		return true, true
	default:
		return false, true
	}
}

func backupTargetLabel(kind string) string {
	switch kind {
	case "nfs":
		return " · NFS"
	case "s3":
		return " · 对象存储"
	default:
		return ""
	}
}

// pruneScheduledCheckpoints keeps the newest retain checkpoints after a
// scheduled checkpoint is created. Only the system backup job, and only a
// name produced by scheduledCheckpointArgs (auto-YYYYMMDD-HHMMSS), may start
// retention. Creating a checkpoint by hand does not list or delete anything.
// It only deletes checkpoints that no longer have children, oldest first.
// A parent kept out of the retain window is left in place while any child,
// including a retained child, still names it. Retention failure is recorded
// on the successful create job instead of failing the checkpoint that
// already exists.
func (w *Worker) pruneScheduledCheckpoints(ctx context.Context, job *store.Job, target command.Target) string {
	// Only the scheduler's own create job may delete older checkpoints.
	// A manual checkpoint-create-as uses the same backup-policy kind, so
	// kind alone would apply scheduled retention to a hand-created point.
	if job.UserID != "system:backup" || !strings.HasPrefix(job.DedupeKey, "backup:") {
		return ""
	}
	name := checkpointArgName(job.ArgsJSON)
	if !scheduledSnapshotName(name) {
		return ""
	}
	policy, err := w.store.BackupPolicyForVM(ctx, job.HostID, checkpointVMName(job.ArgsJSON))
	if err != nil {
		w.log.Warn("load backup policy for retention", "job_id", job.ID, "error", err)
		return "检查点已创建，但保留数量未能核对"
	}
	vm := policy.VMName
	if vm == "" {
		return ""
	}
	listReq := target.Request("virsh", []string{"checkpoint-list", vm, "--parent"}, "", true, 30*time.Second)
	listed, err := w.runner.Run(ctx, listReq)
	if err != nil {
		w.log.Warn("list checkpoints for retention", "job_id", job.ID, "error", err)
		return "检查点已创建，但保留数量未能核对"
	}
	checkpoints := checkpointsFromTable(libvirt.ParseTable(listed.Stdout))
	extra := checkpointNamesToPrune(checkpoints, policy.RetainCount)
	if len(extra) == 0 {
		return ""
	}
	var deleted []string
	for _, name := range extra {
		args := []string{"checkpoint-delete", vm, name}
		if _, err := command.JobMinimumRole("vm-action", "virsh", args); err != nil {
			w.log.Warn("reject checkpoint prune", "job_id", job.ID, "checkpoint", name, "error", err)
			if len(deleted) == 0 {
				return "检查点已创建，但旧检查点未能按保留数量删除"
			}
			return fmt.Sprintf("检查点已创建，已删除 %s，其余旧检查点未能删除", strings.Join(deleted, "、"))
		}
		req := target.Request("virsh", args, "", false, 2*time.Minute)
		if _, err := w.runner.Run(ctx, req); err != nil {
			w.log.Warn("prune checkpoint", "job_id", job.ID, "checkpoint", name, "error", err)
			if len(deleted) == 0 {
				return "检查点已创建，但旧检查点未能按保留数量删除"
			}
			return fmt.Sprintf("检查点已创建，已删除 %s，其余旧检查点未能删除", strings.Join(deleted, "、"))
		}
		deleted = append(deleted, name)
	}
	return "已按保留数量删除旧检查点 " + strings.Join(deleted, "、")
}

func checkpointVMName(argsJSON string) string {
	args := checkpointCreateArgs(argsJSON)
	if args == nil {
		return ""
	}
	return args[1]
}

func checkpointArgName(argsJSON string) string {
	args := checkpointCreateArgs(argsJSON)
	if args == nil {
		return ""
	}
	return args[3]
}

func checkpointCreateArgs(argsJSON string) []string {
	var args []string
	if err := json.Unmarshal([]byte(argsJSON), &args); err != nil || len(args) != 4 || args[0] != "checkpoint-create-as" || args[2] != "--name" {
		return nil
	}
	return args
}

type checkpointNode struct {
	Name    string
	Created string
	Parent  string
}

func checkpointsFromTable(rows [][]string) []checkpointNode {
	out := make([]checkpointNode, 0, len(rows))
	for _, row := range rows {
		if len(row) == 0 || strings.TrimSpace(row[0]) == "" {
			continue
		}
		item := checkpointNode{Name: strings.TrimSpace(row[0])}
		if len(row) > 1 {
			item.Created = strings.TrimSpace(row[1])
		}
		if len(row) > 2 {
			parent := strings.TrimSpace(row[2])
			if parent != "-" && parent != "" {
				item.Parent = parent
			}
		}
		out = append(out, item)
	}
	return out
}

// checkpointNamesToPrune keeps the retain newest checkpoints and returns the
// rest in an order that deletes children before their parents. virsh lists
// Name, Creation Time, Parent. Creation time is minute resolution, so equal
// timestamps keep the listed order, which virsh emits oldest first. An empty
// or invalid retain keeps every checkpoint.
func checkpointNamesToPrune(items []checkpointNode, retain int) []string {
	if retain < 1 || len(items) <= retain {
		return nil
	}
	keep := map[string]bool{}
	rankedItems := make([]rankedCheckpoint, 0, len(items))
	for index, item := range items {
		if item.Name == "" {
			continue
		}
		rankedItems = append(rankedItems, rankedCheckpoint{index: index, created: item.Created, name: item.Name})
	}
	sortRankedNewestFirst(rankedItems)
	for _, item := range rankedItems {
		if len(keep) >= retain {
			break
		}
		keep[item.name] = true
	}
	// A parent still named by a checkpoint outside the retain window cannot
	// be deleted first. A parent of a retained checkpoint can be deleted:
	// libvirt merges its bitmap into that child. Count only the children
	// that this pass will also delete.
	children := map[string]int{}
	for _, item := range items {
		if item.Parent != "" && !keep[item.Name] {
			children[item.Parent]++
		}
	}
	var doomed []string
	for _, item := range items {
		if !keep[item.Name] && item.Name != "" {
			doomed = append(doomed, item.Name)
		}
	}
	var ordered []string
	pending := append([]string(nil), doomed...)
	for len(pending) > 0 {
		next := pending[:0]
		progress := false
		for _, name := range pending {
			if children[name] > 0 {
				next = append(next, name)
				continue
			}
			if keptChildBlocks(items, keep, name) {
				continue
			}
			ordered = append(ordered, name)
			for _, item := range items {
				if item.Name == name && item.Parent != "" {
					children[item.Parent]--
				}
			}
			progress = true
		}
		if !progress {
			return ordered
		}
		pending = next
	}
	return ordered
}

func keptChildBlocks(items []checkpointNode, keep map[string]bool, name string) bool {
	keptChild := false
	otherChild := false
	for _, item := range items {
		if item.Parent != name {
			continue
		}
		if keep[item.Name] {
			keptChild = true
		} else {
			otherChild = true
		}
	}
	return keptChild && otherChild
}

type rankedCheckpoint struct {
	index   int
	created string
	name    string
}

func sortRankedNewestFirst(items []rankedCheckpoint) {
	for i := 1; i < len(items); i++ {
		item := items[i]
		j := i
		for j > 0 && checkpointNewer(item.created, item.index, items[j-1].created, items[j-1].index) {
			items[j] = items[j-1]
			j--
		}
		items[j] = item
	}
}

func checkpointNewer(created string, index int, otherCreated string, otherIndex int) bool {
	if created != otherCreated {
		return created > otherCreated
	}
	return index > otherIndex
}

// snapshotRevertFailureNote explains the libvirt failure that otherwise
// reaches the panel as "An error occurred, but the cause is unknown".
// qemu-img refuses to apply an internal snapshot while a checkpoint bitmap
// is still active, and libvirt does not copy that reason into virsh output.

func libvirtCommandFailureNote(output string) string {
	text := strings.ToLower(output)
	switch {
	case strings.Contains(text, "failed to get domain"):
		return "命令失败：没有找到这台虚拟机。请确认名称是否正确，以及它是否还在这台主机上。虚拟机没有被修改。"
	case strings.Contains(text, "requires <domain> option"):
		return "命令失败：还缺少虚拟机名称。请补上名称后再提交。没有执行修改。"
	case strings.Contains(text, "domain is not running") || strings.Contains(output, "没有在运行") || strings.Contains(output, "没有关闭域"):
		return "命令失败：虚拟机没有在运行。请先启动，再重试这个操作。当前定义没有被修改。"
	case strings.Contains(text, "domain is already active") || strings.Contains(text, "already running") || strings.Contains(output, "域正在运行中") || strings.Contains(output, "域已经活跃"):
		return "命令失败：虚拟机已经在运行。不需要再次启动。"
	}
	return ""
}

func inactiveCheckpoint(output string) bool {
	lower := strings.ToLower(output)
	if strings.Contains(lower, "inactive domain") && (strings.Contains(lower, "checkpoint") || strings.Contains(output, "检查点")) {
		return true
	}
	return strings.Contains(output, "不活跃") && strings.Contains(output, "检查点")
}

func snapshotAlreadyExists(output string) bool {
	lower := strings.ToLower(output)
	return strings.Contains(lower, "already exists") || strings.Contains(output, "已存在")
}

func commandFailureNote(tool string, args []string, output string) string {
	if len(args) == 0 {
		return ""
	}
	switch args[0] {
	case "snapshot-create-as":
		if snapshotAlreadyExists(output) {
			return "快照没有创建：同名快照已经存在。请换一个名称。现有快照和磁盘都没有被修改。"
		}
	case "snapshot-revert":
		if strings.Contains(output, "cause is unknown") || strings.Contains(strings.ToLower(output), "active dirty bitmap") || strings.Contains(output, "活动脏位图") || strings.Contains(output, "活动的脏位图") {
			return "快照恢复失败。若该磁盘仍有增量检查点，检查点位图会挡住内部快照回滚；请先删除检查点后再恢复。虚拟机保持恢复前的状态。"
		}
	case "snapshot-delete":
		if strings.Contains(output, "deletion of non-leaf external snapshot that is not in active chain is not supported") {
			return "不能删除这条外部快照。它不是最外层，而且当前磁盘没有用到它。请先恢复到它的子快照，或先删除子快照。现有快照和磁盘都没有被删除。"
		}
	case "checkpoint-delete":
		if inactiveCheckpoint(output) {
			return "检查点没有删除：虚拟机已关闭，libvirt 不能在关机状态删除检查点。请先启动，再删除。检查点和磁盘都保持原样。"
		}
	case "checkpoint-create-as":
		if inactiveCheckpoint(output) {
			return "检查点没有创建：虚拟机已关闭，libvirt 不能在关机状态创建检查点。请先启动后再创建。磁盘没有被修改。"
		}
		if snapshotAlreadyExists(output) {
			return "检查点没有创建：同名检查点已经存在。请换一个名称。现有检查点和磁盘都没有被修改。"
		}
	case "domfsfreeze", "domfsthaw":
		lower := strings.ToLower(output)
		if strings.Contains(lower, "guest agent is not responding") || strings.Contains(lower, "guest agent is not connected") || strings.Contains(output, "客户机代理未连接") || strings.Contains(output, "虚拟机代理不响应") || (strings.Contains(output, "客户机代理在") && strings.Contains(output, "未响应")) {
			action := "冻结"
			if args[0] == "domfsthaw" {
				action = "解冻"
			}
			return action + "失败：客户机代理没有响应。请先在客户机安装并启动 QEMU Guest Agent。文件系统没有被" + action + "。"
		}
	case "setmem":
		if strings.Contains(output, "cannot set memory higher than max memory") {
			return "内存调整失败：目标超过当前最大内存。请先关机并提高最大内存，再重新设置。"
		}
	case "setvcpus":
		if strings.Contains(output, "CPU topology doesn't match the desired vcpu count") {
			return "最大 vCPU 调整失败：插槽、核心和线程的乘积必须等于新的 vCPU 上限。请先修改 CPU 拓扑，再提高上限。"
		}
	}
	if tool == "virt-install" {
		lower := strings.ToLower(output)
		if strings.Contains(lower, "already exists") || strings.Contains(lower, "already in use") {
			return "创建失败：同名虚拟机已存在。请换一个名称，或先删除现有虚拟机。现有虚拟机和它的磁盘没有被修改。"
		}
	}
	if tool == "virt-clone" {
		lower := strings.ToLower(output)
		if strings.Contains(lower, "already in use") || strings.Contains(lower, "already exists") {
			return "克隆失败：这个名称已经有虚拟机。请换一个名称。原虚拟机和它的磁盘没有被修改。"
		}
		if strings.Contains(lower, "no space left") || strings.Contains(lower, "not enough free space") || strings.Contains(lower, "insufficient") || strings.Contains(lower, "exceed the available pool space") {
			return "克隆失败：目标磁盘空间不足，新磁盘没有创建。请腾出空间或换一块更大的存储后再克隆。原虚拟机和它的磁盘没有被修改。"
		}
	}
	if note := storageSpaceFailureNote(args, output); note != "" {
		return note
	}
	if note := dhcpHostFailureNote(args, output); note != "" {
		return note
	}
	if note := networkDefineFailureNote(args, output); note != "" {
		return note
	}
	return libvirtCommandFailureNote(output)
}

// networkDefineFailureNote explains a virtual network libvirt refused after
// the panel already accepted the XML. A duplicate name is the remaining case:
// the existing network, its bridge, and its firewall rules stay as they were.
func networkDefineFailureNote(args []string, output string) string {
	if len(args) < 1 || args[0] != "net-define" {
		return ""
	}
	text := strings.ToLower(output)
	if strings.Contains(text, "already exists") || strings.Contains(output, "已存在") {
		return "虚拟网络没有创建：同名网络已经存在。请换一个名称。现有网络和它的转发规则没有被修改。"
	}
	return ""
}

func storageSpaceFailureNote(args []string, output string) string {
	if len(args) == 0 {
		return ""
	}
	text := strings.ToLower(output)
	switch args[0] {
	case "vol-create", "vol-create-as", "vol-clone":
		if strings.Contains(text, "exists already") || strings.Contains(text, "already exists") {
			return "卷没有创建：同名卷已经存在。请换一个名称。现有的卷没有被修改。"
		}
		if strings.Contains(text, "is not active") {
			return "卷没有创建：存储池未激活。请先启动存储池后再提交。没有新卷留下。"
		}
	case "vol-resize":
		if strings.Contains(text, "is not active") {
			return "卷没有调整：存储池未激活。请先启动存储池后再提交。现有的卷没有被修改。"
		}
	case "pool-start":
		if strings.Contains(text, "no such file or directory") {
			return "存储池没有启动：目标目录不存在。请先创建该目录并确认面板可以访问，再重新启动。存储池定义还在，卷没有被删除。"
		}
		if strings.Contains(text, "permission denied") {
			return "存储池没有启动：目标目录没有权限。请把目录交给运行面板的用户，或换一个可写目录后再启动。存储池定义还在，卷没有被删除。"
		}
	}
	if args[0] != "vol-create" && args[0] != "vol-create-as" && args[0] != "vol-resize" && args[0] != "vol-clone" {
		return ""
	}
	if !strings.Contains(text, "no space left") && !strings.Contains(text, "not enough free space") && !strings.Contains(text, "cannot allocate") {
		return ""
	}
	return "存储空间不足，卷没有创建或调整完成。请腾出这个存储池的空间，或换一个更小的容量后再提交。已有的卷没有被删除。"
}

// dhcpHostFailureNote explains a static lease that libvirt refused. The panel
// already rejects an address outside the subnet, the gateway, and the
// broadcast address before enqueue. What remains is a network that is not
// running, a MAC or address already reserved, or a delete that names a lease
// which is no longer there. The persistent definition is unchanged.
func dhcpHostFailureNote(args []string, output string) string {
	if len(args) < 5 || args[0] != "net-update" || args[3] != "ip-dhcp-host" {
		return ""
	}
	text := strings.ToLower(output)
	switch args[2] {
	case "add":
		if strings.Contains(text, "network is not running") {
			return "静态租约没有添加：虚拟网络未激活。请先启动网络后再提交。已有的静态租约没有被修改。"
		}
		if strings.Contains(text, "existing dhcp host entry") {
			return "静态租约没有添加：这个 MAC 或地址已经有静态租约。请换一个 MAC 和地址，或先删除原来的租约。已有的静态租约没有被修改。"
		}
	case "delete":
		if strings.Contains(text, "network is not running") {
			return "静态租约没有删除：虚拟网络未激活。请先启动网络后再提交。已有的静态租约没有被修改。"
		}
		if strings.Contains(text, "couldn't locate a matching dhcp host entry") || strings.Contains(text, "could not locate a matching dhcp host entry") {
			return "静态租约没有删除：没有找到这条 MAC 和地址。请核对后再提交。其他静态租约没有被修改。"
		}
	}
	return ""
}
