package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"time"

	"webvirtcloud-go/internal/command"
	"webvirtcloud-go/internal/config"
	"webvirtcloud-go/internal/id"
	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/secret"
	"webvirtcloud-go/internal/store"
	"webvirtcloud-go/internal/webhook"
)

const (
	jobHeartbeatInterval     = 15 * time.Second
	jobHeartbeatStoreTimeout = 5 * time.Second
	jobHeartbeatFailureLimit = 3
	// guestShutdownSettleFor is how long a successful ACPI shutdown may stay
	// running before the job is failed. virsh shutdown only delivers the
	// request; a guest without an agent can accept it and keep running.
	guestShutdownSettleFor = 20 * time.Second
	guestShutdownPollEvery = time.Second
)

var (
	shutdownSettleFor  = guestShutdownSettleFor
	shutdownSettlePoll = guestShutdownPollEvery
)

// Worker consumes DB-backed jobs. PostgreSQL's SKIP LOCKED gives safe
// horizontal scaling without adding Redis or another queue dependency.
type Worker struct {
	cfg    config.Config
	store  *store.Store
	cipher *secret.Cipher
	runner *command.Runner
	hooks  *webhook.Client
	log    *slog.Logger
	id     string
}

func New(cfg config.Config, db *store.Store, cipher *secret.Cipher, runner *command.Runner, hooks *webhook.Client, log *slog.Logger) *Worker {
	return &Worker{cfg: cfg, store: db, cipher: cipher, runner: runner, hooks: hooks, log: log, id: id.New("worker")}
}

func (w *Worker) Run(ctx context.Context) {
	w.publishHeartbeat(ctx)
	if removed, err := w.store.RecoverStaleJobs(ctx, 5*time.Minute); err != nil {
		w.log.Error("recover stale jobs", "error", err)
	} else if removed > 0 {
		w.log.Warn("marked stale jobs failed", "count", removed)
	}

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if removed, err := w.store.RecoverStaleJobs(ctx, 5*time.Minute); err != nil {
					w.log.Error("recover stale jobs", "error", err)
				} else if removed > 0 {
					w.log.Warn("marked stale jobs failed", "count", removed)
				}
			}
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				w.reconcileCluster(ctx)
				w.sampleVMMetrics(ctx)
			}
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				w.publishHeartbeat(ctx)
				w.enqueueDueBackups(ctx)
				w.enqueueDueVMSchedules(ctx)
				if _, err := w.store.PurgeWorkerHeartbeats(ctx, 10*time.Minute); err != nil && ctx.Err() == nil {
					w.log.Warn("purge worker heartbeats", "error", err)
				}
			}
		}
	}()
	for i := 0; i < w.cfg.Workers; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			w.loop(ctx, fmt.Sprintf("%s-%d", w.id, n))
		}(i)
	}
	wg.Wait()
}

func (w *Worker) publishHeartbeat(ctx context.Context) {
	hbCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := w.store.UpsertWorkerHeartbeat(hbCtx, w.id); err != nil && ctx.Err() == nil {
		w.log.Warn("publish worker heartbeat", "error", err)
	}
}

func (w *Worker) loop(ctx context.Context, workerID string) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			for {
				job, err := w.store.ClaimJob(ctx, workerID)
				if err != nil {
					if ctx.Err() == nil {
						w.log.Error("claim job", "error", err)
					}
					break
				}
				if job == nil {
					break
				}
				w.executeSafely(ctx, workerID, job)
			}
		}
	}
}

func (w *Worker) executeSafely(parent context.Context, workerID string, job *store.Job) {
	defer func() {
		if recovered := recover(); recovered != nil {
			w.log.Error("job execution panicked outside command runner",
				"job_id", job.ID, "worker_id", workerID,
				"panic", fmt.Sprint(recovered), "stack", string(debug.Stack()))
			w.finalizePanickedJob(workerID, job)
		}
	}()
	w.execute(parent, workerID, job)
}

func (w *Worker) finalizePanickedJob(workerID string, job *store.Job) {
	defer func() {
		if recovered := recover(); recovered != nil {
			w.log.Error("failed to finalize panicked job",
				"job_id", job.ID, "worker_id", workerID,
				"panic", fmt.Sprint(recovered), "stack", string(debug.Stack()))
		}
	}()
	w.finalize(workerID, job, "failed", "", "任务执行器发生内部错误（panic），详情见服务端日志")
}

func (w *Worker) execute(parent context.Context, workerID string, job *store.Job) {
	runCtx, cancel := context.WithCancel(parent)

	monitorDone := make(chan struct{})
	go func() {
		defer close(monitorDone)
		defer func() {
			if recovered := recover(); recovered != nil {
				w.log.Error("job monitor panicked",
					"job_id", job.ID, "worker_id", workerID,
					"panic", fmt.Sprint(recovered), "stack", string(debug.Stack()))
				cancel()
			}
		}()
		cancelTicker := time.NewTicker(time.Second)
		heartbeatTicker := time.NewTicker(jobHeartbeatInterval)
		defer cancelTicker.Stop()
		defer heartbeatTicker.Stop()
		heartbeatFailures := 0
		noteProgress := func() {
			note := runningJobProgress(job)
			if note == "" {
				return
			}
			progressCtx, progressCancel := context.WithTimeout(runCtx, jobHeartbeatStoreTimeout)
			_, err := w.store.RecordJobProgress(progressCtx, job.ID, workerID, note)
			progressCancel()
			if err != nil && runCtx.Err() == nil {
				w.log.Warn("record job progress", "job_id", job.ID, "error", err)
			}
		}
		noteProgress()
		for {
			select {
			case <-runCtx.Done():
				return
			case <-cancelTicker.C:
				checkCtx, checkCancel := context.WithTimeout(runCtx, jobHeartbeatStoreTimeout)
				requested, err := w.store.JobCancelRequested(checkCtx, job.ID)
				checkCancel()
				if err == nil && requested {
					cancel()
					return
				}
			case <-heartbeatTicker.C:
				heartbeatCtx, heartbeatCancel := context.WithTimeout(runCtx, jobHeartbeatStoreTimeout)
				active, err := w.store.HeartbeatJob(heartbeatCtx, job.ID, workerID)
				heartbeatCancel()
				if err != nil && runCtx.Err() == nil {
					heartbeatFailures++
					w.log.Warn("job heartbeat failed", "job_id", job.ID,
						"consecutive_failures", heartbeatFailures, "error", err)
					if heartbeatFailures >= jobHeartbeatFailureLimit {
						// The job queue may transfer ownership after its stale
						// timeout. Stop the command before that happens rather than
						// continuing a host mutation that the database can no longer
						// attribute to this worker.
						w.log.Error("job heartbeat unavailable; stopping execution", "job_id", job.ID,
							"worker_id", workerID, "consecutive_failures", heartbeatFailures)
						cancel()
						return
					}
				} else if !active && runCtx.Err() == nil {
					w.log.Warn("job ownership lost; stopping execution", "job_id", job.ID, "worker_id", workerID)
					cancel()
					return
				} else if err == nil {
					heartbeatFailures = 0
					noteProgress()
				}
			}
		}
	}()

	var status, output, errText string
	func() {
		// Always stop and join the monitor before finalizing the job. This also
		// runs when the runner panics, so executeSafely cannot leave a monitor
		// goroutine behind while it records the panic.
		defer func() {
			cancel()
			<-monitorDone
		}()
		status, output, errText = w.runJobSafely(runCtx, job)
	}()

	w.finalize(workerID, job, status, output, errText)
}

func (w *Worker) finalize(workerID string, job *store.Job, status, output, errText string) {

	finishCtx, finishCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer finishCancel()
	finished, err := w.store.FinishJob(finishCtx, job.ID, workerID, status, output, errText)
	if err != nil {
		w.log.Error("finish job", "job_id", job.ID, "error", err)
		return
	}
	if !finished {
		w.log.Warn("job state was already finalized; preserving the existing result", "job_id", job.ID, "worker_id", workerID)
		return
	}

	label := job.Label
	if job.Sensitive {
		label = job.Tool + " [敏感参数已隐藏]"
	}
	detail := map[string]any{
		"job_id":   job.ID,
		"label":    label,
		"tool":     job.Tool,
		"status":   status,
		"duration": time.Since(job.CreatedAt).Round(time.Millisecond).String(),
	}
	if errText != "" && !job.Sensitive {
		detail["error"] = errText
	}
	actorName := job.UserID
	if user, err := w.store.GetUserByID(finishCtx, job.UserID); err == nil {
		actorName = user.Username
	}
	if err := w.store.AddAuditReliable(finishCtx, store.Audit{
		ActorID:   job.UserID,
		ActorName: actorName,
		Action:    "job.finished",
		HostID:    job.HostID,
		Detail:    detail,
	}); err != nil {
		w.log.Error("write job completion audit", "job_id", job.ID, "error", err)
	}
	if status == "succeeded" {
		if err := releaseUsageAfterJob(finishCtx, w.store, job); err != nil {
			w.log.Error("release VM usage", "job_id", job.ID, "error", err)
		}
	}
	w.notifyJob(job, status, errText)
}

func eventForFailedJob(job *store.Job) string {
	var args []string
	_ = json.Unmarshal([]byte(job.ArgsJSON), &args)
	switch {
	case job.Kind == "backup-policy":
		return "backup.failed"
	case len(args) > 0 && args[0] == "destroy":
		return "vm.forced_off"
	default:
		return ""
	}
}

func (w *Worker) notifyJob(job *store.Job, status, errText string) {
	if w.hooks == nil || status != "failed" {
		return
	}
	action := eventForFailedJob(job)
	if action == "" {
		return
	}
	var args []string
	_ = json.Unmarshal([]byte(job.ArgsJSON), &args)
	vm := ""
	if len(args) > 1 {
		vm = args[1]
	}
	w.hooks.Send(webhook.Event{Action: action, HostID: job.HostID, VM: vm, JobID: job.ID, Detail: jobFailureDetail(job, status, errText)})
}

func jobFailureDetail(job *store.Job, status, errText string) map[string]any {
	detail := map[string]any{"status": status}
	if job != nil && !job.Sensitive {
		detail["error"] = truncateEvent(errText)
	}
	return detail
}

func truncateEvent(value string) string {
	if len(value) > 300 {
		return value[:300]
	}
	return value
}

func releaseUsageAfterJob(ctx context.Context, db *store.Store, job *store.Job) error {
	if job.Tool != "virsh" {
		return nil
	}
	var args []string
	if err := json.Unmarshal([]byte(job.ArgsJSON), &args); err != nil || len(args) < 2 || args[0] != "undefine" {
		return nil
	}
	return db.ReleaseVMUsage(ctx, job.UserID, job.HostID, args[1])
}

// runningJobProgress names the stage a still-running job is in. It is a
// label, not a percentage: the command does not report how much work remains.
func runningJobProgress(job *store.Job) string {
	if job == nil {
		return ""
	}
	var args []string
	_ = json.Unmarshal([]byte(job.ArgsJSON), &args)
	switch {
	case job.Tool == "virt-clone":
		return "正在完整复制磁盘"
	case job.Kind == "backup-policy" || (len(args) > 0 && (args[0] == "snapshot-create-as" || args[0] == "checkpoint-create-as")):
		return "正在创建检查点"
	case job.Tool == "virt-install":
		return "正在创建虚拟机"
	case job.Tool == "virt-sparsify" || job.Tool == "virt-resize" || (job.Tool == "qemu-img" && len(args) > 0 && (args[0] == "convert" || args[0] == "commit")):
		return "正在处理磁盘"
	case len(args) > 0 && args[0] == "blockpull":
		return "正在合并磁盘"
	case len(args) > 0 && (args[0] == "migrate" || args[0] == "migrate-setmaxdowntime"):
		return "正在迁移"
	case len(args) > 0 && args[0] == "blockcopy":
		return "正在复制磁盘"
	default:
		if strings.TrimSpace(job.Label) != "" {
			return "正在执行：" + strings.TrimSpace(job.Label)
		}
		return "正在执行"
	}
}

// classifyJobRun separates cancellation and timeout from command failures.
// A killed command can still leave a libvirt line such as "already exists"
// in its output. That line must not replace the timeout or cancel result.
func classifyJobRun(ctx context.Context, runErr error, tool string, args []string, output string) (status, message string, done bool) {
	switch ctx.Err() {
	case context.Canceled:
		return "cancelled", "任务已取消", true
	case context.DeadlineExceeded:
		return "failed", "命令执行超时", true
	}
	if runErr == nil {
		return "", "", false
	}
	message = "命令执行失败，请查看任务输出"
	if note := commandFailureNote(tool, args, output); note != "" {
		message = note
	}
	return "failed", message, true
}

func (w *Worker) runJobSafely(ctx context.Context, job *store.Job) (status, output, errText string) {
	defer w.recoverJobPanic(job, &status, &output, &errText)
	return w.runJob(ctx, job)
}

func (w *Worker) recoverJobPanic(job *store.Job, status, output, errText *string) {
	recovered := recover()
	if recovered == nil {
		return
	}
	*status = "failed"
	*output = ""
	*errText = "任务执行器发生内部错误（panic），详情见服务端日志"
	w.log.Error("job runner panicked", "job_id", job.ID, "tool", job.Tool,
		"panic", fmt.Sprint(recovered), "stack", string(debug.Stack()))
}

func (w *Worker) runJob(ctx context.Context, job *store.Job) (string, string, string) {
	var args []string
	if err := json.Unmarshal([]byte(job.ArgsJSON), &args); err != nil {
		w.log.Error("decode job arguments", "job_id", job.ID, "tool", job.Tool, "error", err)
		return "failed", "", "保存的任务参数损坏，详情见服务端日志"
	}
	readOnly, _ := command.Classify(job.Tool, args)
	if job.ReadOnly && !readOnly {
		return "failed", "", "任务被标记为只读，但命令不是只读操作，已拒绝执行"
	}
	sensitive := job.Sensitive
	if job.Kind == "command" {
		computed, _ := command.Sensitive(job.Tool, args)
		sensitive = sensitive || computed
	}
	job.Sensitive = sensitive
	user, err := w.store.GetUserByID(ctx, job.UserID)
	if err != nil {
		if !store.IsNotFound(err) {
			w.log.Error("load job user", "job_id", job.ID, "user_id", job.UserID, "error", err)
		}
		return "failed", "", "任务发起人不存在或无法读取"
	}
	if err := validateJobPrincipal(user, job.Kind, job.Tool, args, sensitive); err != nil {
		return "failed", "", err.Error()
	}
	if len(args) > 0 && args[0] == "net-define" {
		if err := command.ValidateNetworkXML(job.Stdin); err != nil {
			return "failed", "", "虚拟网络定义无效"
		}
	}
	if len(args) >= 4 && (args[0] == "attach-device" || args[0] == "detach-device") && args[2] == "/dev/stdin" && args[3] == "--config" && strings.Contains(job.Stdin, "<interface ") {
		if err := command.ValidateNICXML(job.Stdin); err != nil {
			return "failed", "", "网卡定义无效"
		}
	}
	if len(args) > 0 && args[0] == "nodedev-define" {
		if err := command.ValidateMDEVDefine(job.Stdin); err != nil {
			return "failed", "", "mediated device definition rejected"
		}
	}
	if len(args) > 0 && args[0] == "pool-define" {
		if err := command.ValidateStoragePoolXML(job.Stdin); err != nil {
			return "failed", "", "存储池定义无效"
		}
	}
	if strings.TrimSpace(job.HostID) == "" {
		return "failed", "", "任务缺少主机配置；为避免误在本机执行，已拒绝运行"
	}

	host, err := w.store.GetHost(ctx, job.HostID)
	if err != nil {
		if store.IsNotFound(err) {
			return "failed", "", "主机配置不存在"
		}
		w.log.Error("load job host", "job_id", job.ID, "host_id", job.HostID, "error", err)
		return "failed", "", "读取主机配置失败，详情见服务端日志"
	}
	if !host.Enabled {
		return "failed", "", "主机已禁用"
	}
	if w.cipher == nil {
		return "failed", "", "服务端加密密钥未配置"
	}
	uri, err := w.cipher.OpenFor("host:"+host.ID, host.URICiphertext)
	if err != nil {
		w.log.Error("decrypt job host credentials", "job_id", job.ID, "host_id", host.ID, "error", err)
		return "failed", "", "解密主机连接信息失败，详情见服务端日志"
	}
	target, err := command.ResolveTarget(strings.TrimSpace(uri))
	if err != nil {
		w.log.Error("resolve job host target", "job_id", job.ID, "host_id", host.ID, "error", err)
		return "failed", "", "解析主机执行目标失败，详情见服务端日志"
	}
	if err := target.Supports(job.Tool); err != nil {
		return "failed", "", err.Error()
	}

	timeout := time.Duration(job.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = w.cfg.CommandTimeout
	}
	req := target.Request(job.Tool, args, job.Stdin, job.ReadOnly, timeout)
	if err := w.runner.Validate(req); err != nil {
		w.log.Warn("validate queued job", "job_id", job.ID, "tool", job.Tool, "error", err)
		return "failed", "", "任务执行前校验失败: " + err.Error()
	}
	start := time.Now()
	result, err := w.runner.Run(ctx, req)
	output := command.RedactOutput(job.Tool, args, result.Output())
	if status, message, done := classifyJobRun(ctx, err, job.Tool, args, output); done {
		return status, output, message
	}
	w.log.Info("job command finished", "job_id", job.ID, "tool", job.Tool, "target", target.Label, "duration", time.Since(start).String())
	if job.Kind == "backup-policy" {
		if note := w.pruneScheduledCheckpoints(ctx, job, target); note != "" {
			output = strings.TrimSpace(output + "\n" + note)
		}
	}
	if note := w.pruneScheduledSnapshots(ctx, job, target); note != "" {
		output = strings.TrimSpace(output + "\n" + note)
	}
	if note := w.settleGuestShutdown(ctx, job, target, args); note != "" {
		return "failed", output, note
	}
	if note := w.settleLiveMemory(ctx, job, target, args); note != "" {
		return "failed", output, note
	}
	return "succeeded", output, ""
}

// settleLiveMemory checks a live setmem against dominfo. virsh exits 0 when
// the request is accepted even if the domain has no balloon device, so the
// running allocation stays at the previous size. The persistent config may
// already have changed; the job must not report success while Used memory
// still differs from the requested size.
func (w *Worker) settleLiveMemory(ctx context.Context, job *store.Job, target command.Target, args []string) string {
	if job.Tool != "virsh" || len(args) < 4 || args[0] != "setmem" {
		return ""
	}
	live := false
	for _, arg := range args[3:] {
		if arg == "--live" || arg == "--current" {
			live = true
		}
	}
	if !live {
		return ""
	}
	if err := libvirt.ValidateName(args[1]); err != nil {
		return "内存调整命令已结束，但虚拟机名称无法用于核对其实际内存。请用 virsh dominfo 确认运行中的内存。"
	}
	wantKiB, err := strconv.ParseUint(args[2], 10, 64)
	if err != nil || wantKiB == 0 {
		return ""
	}
	probe, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	result, err := w.runner.Run(probe, target.Request("virsh", []string{"dominfo", args[1]}, "", true, 8*time.Second))
	if err != nil {
		return "内存调整命令已结束，但无法读取运行中的内存。请用 virsh dominfo 确认；没有 balloon 设备时在线调整不会生效。"
	}
	info := libvirt.CanonicalDomainInfo(libvirt.ParseKeyValue(result.Stdout))
	got := memoryKiB(info["Used memory"])
	if got == wantKiB {
		return ""
	}
	maxKiB := memoryKiB(info["Max memory"])
	if maxKiB > 0 && got == maxKiB && wantKiB < maxKiB {
		return fmt.Sprintf("内存调整命令已结束，但运行中的内存停在最大内存 %s，没有变成 %s。没有可用的 balloon 时，libvirt 接受在线调整后仍会保持最大内存。下次启动配置可能已经写入，请关机后再确认。", formatKiB(maxKiB), formatKiB(wantKiB))
	}
	return fmt.Sprintf("内存调整命令已结束，但运行中的内存仍是 %s，没有变成 %s。虚拟机没有响应 balloon，在线调整未生效。下次启动配置可能已经写入，请关机后再确认。", formatKiB(got), formatKiB(wantKiB))
}

func memoryKiB(value string) uint64 {
	fields := strings.Fields(strings.ReplaceAll(value, ",", ""))
	if len(fields) == 0 {
		return 0
	}
	number, err := strconv.ParseUint(fields[0], 10, 64)
	if err != nil {
		return 0
	}
	unit := "KiB"
	if len(fields) > 1 {
		unit = fields[1]
	}
	switch strings.ToLower(unit) {
	case "b", "bytes":
		return number / 1024
	case "kib":
		return number
	case "mib":
		return number * 1024
	case "gib":
		return number * 1024 * 1024
	default:
		return 0
	}
}

func formatKiB(kiB uint64) string {
	if kiB == 0 {
		return "未知"
	}
	if kiB%(1024*1024) == 0 {
		return fmt.Sprintf("%d GiB", kiB/(1024*1024))
	}
	if kiB%1024 == 0 {
		return fmt.Sprintf("%d MiB", kiB/1024)
	}
	return fmt.Sprintf("%d KiB", kiB)
}

// settleGuestShutdown checks that an ACPI shutdown actually stopped the
// domain. The virsh command succeeds when the request is delivered, even if
// the guest ignores it. The job then fails and names the still-running state
// so the task result matches virsh dominfo. Reboot is not settled: the domain
// is expected to be running again. A cancelled job is left to the caller.
func (w *Worker) settleGuestShutdown(ctx context.Context, job *store.Job, target command.Target, args []string) string {
	if job.Tool != "virsh" || len(args) != 2 || args[0] != "shutdown" {
		return ""
	}
	if err := libvirt.ValidateName(args[1]); err != nil {
		return "关机请求已发出，但虚拟机名称无法用于核对真实状态。请用 virsh dominfo 确认是否已经关机。"
	}
	deadline := time.Now().Add(shutdownSettleFor)
	var lastState string
	var sawState bool
	for {
		if ctx.Err() == context.Canceled {
			return ""
		}
		state, err := readDomainState(ctx, w.runner, target, args[1])
		if err == nil {
			sawState = true
			lastState = state
			if guestPoweredOff(state) {
				return ""
			}
		}
		if !time.Now().Before(deadline) || ctx.Err() != nil {
			break
		}
		timer := time.NewTimer(shutdownSettlePoll)
		select {
		case <-ctx.Done():
			timer.Stop()
		case <-timer.C:
		}
		if ctx.Err() == context.Canceled {
			return ""
		}
	}
	if !sawState {
		return "关机请求已发出，但无法读取虚拟机真实状态。请用 virsh dominfo 确认；域仍在运行时可以强制断电。"
	}
	if lastState == "" {
		lastState = "未知"
	}
	return "关机请求已发出，但虚拟机仍为" + lastState + "。客户机没有完成 ACPI 关机。可以强制断电。"
}

func readDomainState(ctx context.Context, runner *command.Runner, target command.Target, name string) (string, error) {
	probe, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	result, err := runner.Run(probe, target.Request("virsh", []string{"dominfo", name}, "", true, 8*time.Second))
	if err != nil {
		return "", err
	}
	state := strings.TrimSpace(libvirt.CanonicalDomainInfo(libvirt.ParseKeyValue(result.Stdout))["State"])
	if state == "" {
		return "", fmt.Errorf("dominfo has no state")
	}
	return state, nil
}

func guestPoweredOff(state string) bool {
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "shut off", "crashed":
		return true
	default:
		// "shutdown" means ACPI shutdown is still in progress. Treating it
		// as finished would mark a still-stopping guest as successfully off.
		return false
	}
}

func validateJobPrincipal(user store.User, kind, tool string, args []string, sensitive bool) error {
	// Bearer-token automation principals are intentionally marked disabled so
	// they cannot authenticate through the browser. Their jobs still need a
	// durable foreign-key owner, but the role is revalidated below on every run.
	if user.Disabled && !store.IsSystemUserID(user.ID) {
		return fmt.Errorf("任务发起人已被禁用")
	}
	if err := authorizeQueuedJob(kind, tool, args, user.Role); err != nil {
		return err
	}
	if sensitive && user.Role != command.RoleAdmin {
		return fmt.Errorf("敏感命令仅允许由当前仍处于启用状态的管理员执行")
	}
	return nil
}

func authorizeQueuedJob(kind, tool string, args []string, role string) error {
	minimumRole, err := command.JobMinimumRole(kind, tool, args)
	if err != nil {
		return fmt.Errorf("任务类型与工具组合不合法: %w", err)
	}
	if !command.RoleAllows(role, minimumRole) {
		return fmt.Errorf("任务发起人的当前角色已无权执行该类任务")
	}
	return nil
}
