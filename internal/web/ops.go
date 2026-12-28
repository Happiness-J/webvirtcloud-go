package web

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"webvirtcloud-go/internal/command"
	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

type opsVMView struct {
	Name          string
	ID            string
	State         string
	Autostart     string
	VCPU          string
	MemoryCurrent string
	MemoryMaximum string
	CPUTime       string
}

func (s *Server) hostOpsPage(w http.ResponseWriter, r *http.Request) {
	host, err := s.db.GetHost(r.Context(), r.PathValue("id"))
	if err != nil {
		s.hostLookupError(w, r, err)
		return
	}
	if !s.hostVisibleOrDeny(w, r, host.ID) {
		return
	}

	probeCtx, cancel := context.WithTimeout(r.Context(), hostPageProbeTimeout)
	defer cancel()
	hostStatsCh := make(chan libvirt.HostResourceStats, 1)
	go func() {
		hostStatsCh <- s.libvirt.HostResourceStats(probeCtx, host.ID)
	}()

	domains, domainsErr := s.libvirt.ListDomains(probeCtx, host.ID)
	if domainsErr == nil {
		domains, domainsErr = s.domainsVisibleToSession(r, host.ID, domains)
	}
	hostStats := <-hostStatsCh
	warnings := append([]string(nil), hostStats.Warnings...)
	rules, ruleErr := s.db.ListAlertRules(r.Context(), host.ID)
	if ruleErr != nil {
		s.logRequestError(r, "load alert rules", ruleErr)
		warnings = append(warnings, "阈值告警规则读取失败")
	}
	page := pageData{Title: "运维工作台 · " + host.Name, Nav: "hosts", Data: map[string]any{
		"Host": host, "Domains": domains, "ResourceRows": []opsVMView{},
		"Tags": map[string][]string{}, "HostRows": readableStats(hostStats.NodeInfo), "ResourceSummary": resourceSummary(hostStats.CPUStats, hostStats.MemoryStats),
		"CPUStats": readableStats(hostStats.CPUStats), "MemoryStats": readableStats(hostStats.MemoryStats), "Warnings": warnings,
		"AlertRules": rules,
	}}
	if domainsErr != nil {
		s.logRequestError(r, "load operations domains", domainsErr)
		warnings = append(warnings, "虚拟机清单读取失败")
		page.Flash = "部分运维数据读取失败，请检查主机连接或查看服务日志。"
		page.FlashType = "warn"
	} else {
		stats, statsErr := s.libvirt.DomainStats(probeCtx, host.ID)
		if statsErr != nil {
			s.logRequestError(r, "load operations domain stats", statsErr)
			warnings = append(warnings, "虚拟机资源统计读取失败")
			page.Flash = "宿主机状态已加载，但虚拟机资源统计暂不可用。"
			page.FlashType = "warn"
		}
		rows := buildOpsVMRows(domains, stats)
		tags, tagErr := s.db.ListVMTags(r.Context(), host.ID)
		if tagErr == nil {
			page.Data.(map[string]any)["Tags"] = tags
			if wanted := strings.TrimSpace(r.URL.Query().Get("tag")); wanted != "" {
				matched := rows[:0]
				for _, row := range rows {
					for _, tag := range tags[row.Name] {
						if tag == wanted {
							matched = append(matched, row)
						}
					}
				}
				rows = matched
				page.Data.(map[string]any)["ActiveTag"] = wanted
			}
		}
		page.Data.(map[string]any)["ResourceRows"] = rows
	}
	page.Data.(map[string]any)["Warnings"] = warnings
	s.render(w, r, "ops", page)
}

func buildOpsVMRows(domains []libvirt.Domain, stats []libvirt.DomainResourceStats) []opsVMView {
	byName := make(map[string]libvirt.DomainResourceStats, len(stats))
	for _, item := range stats {
		byName[item.Name] = item
	}
	rows := make([]opsVMView, 0, len(domains))
	for _, domain := range domains {
		row := opsVMView{Name: domain.Name, ID: domain.ID, State: domain.State, Autostart: domain.Autostart, VCPU: "-", MemoryCurrent: "-", MemoryMaximum: "-", CPUTime: "-"}
		if domain.VCPUs > 0 {
			row.VCPU = strconv.Itoa(domain.VCPUs)
		}
		row.MemoryCurrent = "未报告实际占用"
		row.MemoryMaximum = formatKiB(domain.MaxMemoryKiB)
		if item, ok := byName[domain.Name]; ok {
			if item.State != "" && item.State != "unknown" {
				row.State = item.State
			}
			if usedKiB, ok := guestMemoryUsedKiB(item); ok {
				row.MemoryCurrent = formatKiB(usedKiB)
			}
			if item.BalloonMaximum > 0 {
				row.MemoryMaximum = formatKiB(item.BalloonMaximum)
			}
			row.CPUTime = formatCPUTime(item.CPUTimeNanos)
		}
		if row.ID == "" {
			row.ID = "-"
		}
		rows = append(rows, row)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Name < rows[j].Name })
	return rows
}

func formatBytes(value uint64) string {
	if value == 0 {
		return "-"
	}
	const unit = 1024.0
	units := []string{"B", "KiB", "MiB", "GiB", "TiB", "PiB"}
	size := float64(value)
	index := 0
	for size >= unit && index < len(units)-1 {
		size /= unit
		index++
	}
	if index == 0 {
		return fmt.Sprintf("%d %s", value, units[index])
	}
	return fmt.Sprintf("%.1f %s", size, units[index])
}

func formatKiB(value uint64) string {
	if value == 0 {
		return "-"
	}
	return formatBytes(value * 1024)
}

func formatCPUTime(nanos uint64) string {
	if nanos == 0 {
		return "-"
	}
	seconds := nanos / uint64(time.Second)
	if seconds == 0 {
		return "不足 1 秒"
	}
	days := seconds / 86400
	hours := (seconds % 86400) / 3600
	minutes := (seconds % 3600) / 60
	if days > 0 {
		return fmt.Sprintf("%dd %02dh", days, hours)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh %02dm", hours, minutes)
	}
	if minutes == 0 {
		return fmt.Sprintf("%d 秒", seconds)
	}
	return fmt.Sprintf("%dm", minutes)
}

var batchVMActionLabels = map[string]string{
	"start":           "启动",
	"snapshot":        "快照",
	"snapshot-delete": "删除快照",
	"backup":          "备份",
	"backup-delete":   "删除备份",
	"delete":          "删除",
	"migrate":         "迁移",
	"shutdown":        "正常关机",
	"reboot":          "重启",
	"suspend":         "挂起",
	"resume":          "恢复",
	"autostart-on":    "启用自启动",
	"autostart-off":   "取消自启动",
}

func normalizeBatchVMNames(values []string) ([]string, error) {
	seen := make(map[string]struct{}, len(values))
	names := make([]string, 0, len(values))
	for _, value := range values {
		name := strings.TrimSpace(value)
		if name == "" {
			continue
		}
		if err := libvirt.ValidateName(name); err != nil {
			return nil, fmt.Errorf("虚拟机名称无效")
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		names = append(names, name)
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("请至少选择一台虚拟机")
	}
	if len(names) > 50 {
		return nil, fmt.Errorf("单次批量操作最多选择 50 台虚拟机")
	}
	return names, nil
}

func batchActionCompatible(action, state string) bool {
	state = strings.ToLower(strings.TrimSpace(state))
	switch action {
	case "start":
		return state == "shut off" || state == "crashed"
	case "shutdown", "suspend":
		// A paused domain is not running. virsh shutdown returns
		// "domain is not running" and leaves it paused, so batch shutdown
		// matches the single-VM rule and refuses that state before a job.
		return state == "running"
	case "reboot":
		// virsh reboot reports success for a paused domain but leaves it
		// paused. ACPI reboot needs a running guest, matching the single-VM
		// rule, so the batch is refused before a job is queued.
		return state == "running"
	case "resume":
		return state == "paused"
	case "migrate":
		// Batch migration always queues `virsh migrate --live`. A shut-off
		// or still-shutting-down domain cannot take that path; offline
		// migration is a different command and is not offered here.
		return state == "running" || state == "paused"
	case "autostart-on", "autostart-off", "snapshot", "snapshot-delete":
		return true
	case "backup", "backup-delete":
		// checkpoint-create-as and checkpoint-delete both need a live QEMU
		// process. A shut-off domain fails with "inactive domain" and the
		// bitmap is left unchanged, so the batch must not queue that job.
		return state == "running" || state == "paused"
	case "delete":
		// undefine of a running domain only drops persistence and leaves the
		// guest running. A crashed domain is already stopped, same as the
		// single-VM and API delete paths, so the batch may queue undefine.
		return vmStoppedForDelete(state)
	default:
		return false
	}
}

func batchNeedsConfirmation(action string) bool {
	switch action {
	case "shutdown", "reboot", "suspend", "migrate", "delete", "snapshot-delete", "backup-delete":
		return true
	default:
		return false
	}
}

func (s *Server) vmBatchAction(w http.ResponseWriter, r *http.Request) {
	host, err := s.db.GetHost(r.Context(), r.PathValue("id"))
	if err != nil {
		s.hostLookupError(w, r, err)
		return
	}
	if !s.hostVisibleOrDeny(w, r, host.ID) {
		return
	}
	opsURL := "/hosts/" + host.ID + "/ops"
	action := strings.TrimSpace(r.Form.Get("action"))
	if _, ok := batchVMActionLabels[action]; !ok {
		s.redirectError(w, r, opsURL, "请选择有效的批量操作")
		return
	}
	names, err := normalizeBatchVMNames(r.Form["vm"])
	if err != nil {
		s.redirectError(w, r, opsURL, err.Error())
		return
	}
	if batchNeedsConfirmation(action) && r.Form.Get("confirm") != "yes" {
		s.redirectError(w, r, opsURL, "批量关机、重启、挂起、热迁移、删除虚拟机、删除快照或删除备份需要显式确认")
		return
	}
	domains, err := s.libvirt.ListDomains(r.Context(), host.ID)
	if err != nil {
		s.logRequestError(r, "load batch domains", err)
		s.redirectError(w, r, opsURL, "无法读取当前虚拟机状态，请稍后重试")
		return
	}
	states := make(map[string]string, len(domains))
	for _, domain := range domains {
		states[domain.Name] = domain.State
	}
	for _, name := range names {
		state, ok := states[name]
		if !ok {
			s.redirectError(w, r, opsURL, fmt.Sprintf("虚拟机 %s 不存在或已被删除", name))
			return
		}
		if !batchActionCompatible(action, state) {
			s.redirectError(w, r, opsURL, fmt.Sprintf("虚拟机 %s 当前状态为 %s，不能执行%s", name, state, batchVMActionLabels[action]))
			return
		}
	}
	sess, _ := sessionFrom(r.Context())
	if sess.User.Role != "admin" && !strings.HasPrefix(sess.User.ID, store.SystemUserIDPrefix) {
		access, accessErr := s.db.ListVMAccess(r.Context(), sess.User.ID)
		if accessErr != nil {
			s.logRequestError(r, "load batch vm access", accessErr)
			s.redirectError(w, r, opsURL, "无法核对虚拟机授权，批量操作未提交")
			return
		}
		if !batchVMsGranted(host.ID, names, access) {
			s.redirectError(w, r, opsURL, "当前账号没有其中一台虚拟机的授权，批量操作未提交")
			return
		}
	}
	point := ""
	if action == "snapshot" || action == "snapshot-delete" || action == "backup" || action == "backup-delete" {
		var err error
		point, err = batchSnapshotName(r.Form.Get("snapshot"))
		if err != nil {
			s.redirectError(w, r, opsURL, "恢复点名称无效")
			return
		}
		for _, name := range names {
			if action == "snapshot" || action == "snapshot-delete" {
				snapshots, snapErr := s.libvirt.ListSnapshots(r.Context(), host.ID, name)
				if snapErr != nil {
					s.logRequestError(r, "load batch snapshots", snapErr)
					s.redirectError(w, r, opsURL, fmt.Sprintf("无法读取虚拟机 %s 的快照，批量操作未提交", name))
					return
				}
				taken := batchSnapshotTaken(snapshots, point)
				if action == "snapshot" && taken {
					s.redirectError(w, r, opsURL, fmt.Sprintf("虚拟机 %s 已有同名快照，请换一个名称。现有快照和磁盘都没有被修改。", name))
					return
				}
				if action == "snapshot-delete" {
					if !taken {
						s.redirectError(w, r, opsURL, fmt.Sprintf("虚拟机 %s 没有名为 %s 的快照，批量删除未提交", name, point))
						return
					}
					if childErr := snapshotDeleteError(snapshots, point); childErr != nil {
						s.redirectError(w, r, opsURL, fmt.Sprintf("虚拟机 %s：%s。批量删除未提交，已有快照没有被修改。", name, childErr.Error()))
						return
					}
				}
			}
			if action == "backup" || action == "backup-delete" {
				backups, backupErr := s.libvirt.ListBackups(r.Context(), host.ID, name)
				if backupErr != nil {
					s.logRequestError(r, "load batch backups", backupErr)
					s.redirectError(w, r, opsURL, fmt.Sprintf("无法读取虚拟机 %s 的检查点，批量操作未提交", name))
					return
				}
				taken := knownCheckpoint(backups, point)
				if action == "backup" && taken {
					s.redirectError(w, r, opsURL, fmt.Sprintf("虚拟机 %s 已有同名检查点，请换一个名称。现有检查点和磁盘都没有被修改。", name))
					return
				}
				if action == "backup-delete" {
					if !taken {
						s.redirectError(w, r, opsURL, fmt.Sprintf("虚拟机 %s 没有名为 %s 的检查点，批量删除未提交", name, point))
						return
					}
					if childErr := checkpointDeleteError(backups, point); childErr != nil {
						s.redirectError(w, r, opsURL, fmt.Sprintf("虚拟机 %s：%s。批量删除未提交，已有检查点没有被修改。", name, childErr.Error()))
						return
					}
				}
			}
		}
	}
	if action == "migrate" {
		target := strings.TrimSpace(r.Form.Get("target"))
		if _, err := migrationArgs("web", target, "", false); err != nil {
			s.redirectError(w, r, opsURL, err.Error())
			return
		}
		for _, name := range names {
			detail, detailErr := s.libvirt.Detail(r.Context(), host.ID, name, false)
			if detailErr != nil {
				s.logRequestError(r, "load batch migration disks", detailErr)
				s.redirectError(w, r, opsURL, fmt.Sprintf("无法读取虚拟机 %s 的磁盘，批量迁移未提交", name))
				return
			}
			check := s.migrationPrecheckTarget(r, host.ID, target, detail.BlockList)
			if !check.OK {
				s.redirectError(w, r, opsURL, fmt.Sprintf("虚拟机 %s 迁移前检查未通过：%s", name, strings.Join(check.Reasons, "；")))
				return
			}
		}
	}
	if action == "delete" {
		for _, name := range names {
			protected, protectErr := s.vmDeleteProtected(r.Context(), host.ID, name)
			if protectErr != nil {
				s.logRequestError(r, "load batch delete protection", protectErr)
				s.redirectError(w, r, opsURL, fmt.Sprintf("无法核对虚拟机 %s 的删除保护，批量删除未提交", name))
				return
			}
			if protected {
				s.redirectError(w, r, opsURL, fmt.Sprintf("虚拟机 %s 已开启删除保护，批量删除未提交", name))
				return
			}
		}
	}
	jobIDs := make([]string, 0, len(names))
	for _, name := range names {
		args, _, err := batchArgs(action, name, point, r.Form.Get("target"))
		if err != nil {
			s.redirectError(w, r, opsURL, err.Error())
			return
		}
		minimumRole, err := command.JobMinimumRole("vm-action", "virsh", args)
		if err != nil || !command.RoleAllows(sess.User.Role, minimumRole) {
			s.redirectError(w, r, opsURL, "当前角色无权执行该批量操作，已全部取消")
			return
		}
		label := fmt.Sprintf("批量%s: %s", batchVMActionLabels[action], name)
		timeout := 300
		if action == "migrate" {
			timeout = 3600
		}
		jobID, err := s.enqueueCommand(r, sess.User, host.ID, "vm-action", label, "virsh", args, "", boundedOperationTimeout(s.cfg.MaxTimeout, timeout))
		if err != nil {
			if len(jobIDs) == 0 {
				s.redirectError(w, r, opsURL, err.Error())
				return
			}
			message := fmt.Sprintf("已提交 %d 个批量任务，后续任务未能提交：%s。已提交的任务不会自动撤回。", len(jobIDs), err.Error())
			http.Redirect(w, r, flashURL("/jobs", message, "error"), http.StatusSeeOther)
			return
		}
		jobIDs = append(jobIDs, jobID)
	}
	if len(jobIDs) == 1 {
		// #nosec G710 -- jobID is generated by the enqueue path and the destination is a local fixed prefix.
		http.Redirect(w, r, "/jobs/"+jobIDs[0], http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, flashURL("/jobs", fmt.Sprintf("已提交 %d 个批量任务", len(jobIDs)), "ok"), http.StatusSeeOther)
}

// vmResourceArgs builds the virsh arguments for a CPU or memory resize.
// maxVCPUs and maxMemoryKiB are the configured limits. When they are known,
// targets above them are rejected here instead of failing later as a job.
func parseMemoryKiB(value string) uint64 {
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
	case "tib":
		return number * 1024 * 1024 * 1024
	default:
		return 0
	}
}

func vmResourceArgs(kind, vm, scope, rawValue, state, currentVCPUText string, maxVCPUs int, maxVCPUsKnown bool, maxMemoryKiB uint64, maxMemoryKnown bool) ([]string, string, error) {
	if err := libvirt.ValidateName(vm); err != nil {
		return nil, "", fmt.Errorf("虚拟机名称无效")
	}
	state = strings.ToLower(strings.TrimSpace(state))
	scope = strings.ToLower(strings.TrimSpace(scope))
	if scope == "" {
		scope = "config"
	}
	if scope != "config" && scope != "live" {
		return nil, "", fmt.Errorf("请选择配置持久化或在线生效")
	}
	if scope == "live" && kind != "cpu-max" && state != "running" && state != "paused" {
		return nil, "", fmt.Errorf("在线资源调整要求虚拟机正在运行")
	}
	scopeFlags := []string{"--config"}
	scopeLabel := "下次启动生效"
	if scope == "live" {
		scopeFlags = []string{"--live", "--config"}
		scopeLabel = "在线并持久化"
	}
	switch kind {
	case "cpu", "cpu-max":
		if kind == "cpu-max" && state != "shut off" {
			return nil, "", fmt.Errorf("最大 vCPU 上限只能在虚拟机关机时修改")
		}
		count, err := strconv.Atoi(strings.TrimSpace(rawValue))
		if err != nil || count < 1 || count > 1024 {
			return nil, "", fmt.Errorf("vCPU 数量必须在 1-1024 之间")
		}
		if kind == "cpu" && !maxVCPUsKnown {
			return nil, "", fmt.Errorf("无法读取当前最大 vCPU 上限，已拒绝调整，避免超过上限后才失败")
		}
		if kind == "cpu" && maxVCPUsKnown && maxVCPUs > 0 && count > maxVCPUs {
			return nil, "", fmt.Errorf("目标 vCPU 数量超过最大上限 %d，请先提高上限（需关机）", maxVCPUs)
		}
		if kind == "cpu" && scope == "live" {
			current, currentKnown := parseCurrentVCPUs(currentVCPUText)
			if !currentKnown {
				return nil, "", fmt.Errorf("无法读取当前 vCPU 数量，已拒绝在线调整")
			}
			if count > current && maxVCPUsKnown && maxVCPUs > 0 && current >= maxVCPUs {
				return nil, "", fmt.Errorf("当前 vCPU 已达到上限 %d，在线无法继续增加。请先关机，再提高上限", maxVCPUs)
			}
		}
		if kind == "cpu-max" {
			return []string{"setvcpus", vm, strconv.Itoa(count), "--maximum", "--config"}, fmt.Sprintf("%s: 设置最大 vCPU 为 %d", vm, count), nil
		}
		args := append([]string{"setvcpus", vm, strconv.Itoa(count)}, scopeFlags...)
		return args, fmt.Sprintf("%s: %s vCPU 为 %d", vm, scopeLabel, count), nil
	case "memory", "memory-max":
		if kind == "memory-max" && state != "shut off" {
			return nil, "", fmt.Errorf("最大内存只能在虚拟机关机时修改")
		}
		bytes, err := parseScaledAmount(strings.ToUpper(strings.TrimSpace(rawValue)))
		if err != nil || bytes%1024 != 0 {
			return nil, "", fmt.Errorf("内存容量格式无效，例如 4G")
		}
		kiB := bytes / 1024
		if kiB < 64*1024 || kiB > 1<<40 {
			return nil, "", fmt.Errorf("内存容量必须在 64 MiB 到 1 TiB 之间")
		}
		if kind == "memory" && !maxMemoryKnown {
			return nil, "", fmt.Errorf("无法读取当前最大内存，已拒绝调整，避免超过上限后才失败")
		}
		if kind == "memory" && maxMemoryKiB > 0 && kiB > maxMemoryKiB {
			return nil, "", fmt.Errorf("目标内存超过最大内存（%s），请先提高上限（需关机）", formatBytes(maxMemoryKiB*1024))
		}
		if kind == "memory-max" {
			return []string{"setmaxmem", vm, strconv.FormatUint(kiB, 10), "--config"}, fmt.Sprintf("%s: 设置最大内存为 %s", vm, strings.ToUpper(strings.TrimSpace(rawValue))), nil
		}
		args := append([]string{"setmem", vm, strconv.FormatUint(kiB, 10)}, scopeFlags...)
		return args, fmt.Sprintf("%s: %s内存为 %s", vm, scopeLabel, strings.ToUpper(strings.TrimSpace(rawValue))), nil
	default:
		return nil, "", fmt.Errorf("不支持的资源调优类型")
	}
}

func (s *Server) vmResourceAction(w http.ResponseWriter, r *http.Request) {
	host, err := s.db.GetHost(r.Context(), r.PathValue("id"))
	if err != nil {
		s.hostLookupError(w, r, err)
		return
	}
	vmName := r.PathValue("vm")
	if err := libvirt.ValidateName(vmName); err != nil {
		s.redirectError(w, r, "/hosts/"+host.ID+"/vms", "虚拟机名称无效")
		return
	}
	if !s.hostVisibleOrDeny(w, r, host.ID) || !s.vmVisibleOrDeny(w, r, host.ID, vmName) {
		return
	}
	info, err := s.libvirt.DomainInfo(r.Context(), host.ID, vmName)
	if err != nil {
		s.redirectError(w, r, vmRedirect(host.ID, vmName), "无法读取虚拟机当前状态")
		return
	}
	kind := strings.TrimSpace(r.Form.Get("kind"))
	var rawValue string
	if kind == "memory" || kind == "memory-max" {
		rawValue = r.Form.Get("memory_amount")
	} else {
		rawValue = r.Form.Get("cpu_count")
	}
	maxVCPUs, maxVCPUErr := s.libvirt.MaxVCPUs(r.Context(), host.ID, vmName)
	maxMemoryKiB := parseMemoryKiB(info["Max memory"])
	memoryKnown := strings.TrimSpace(info["Max memory"]) != "" && maxMemoryKiB > 0
	args, label, err := vmResourceArgs(kind, vmName, r.Form.Get("scope"), rawValue, info["State"], info["CPU(s)"], maxVCPUs, maxVCPUErr == nil, maxMemoryKiB, memoryKnown)
	if err != nil {
		s.redirectError(w, r, vmRedirect(host.ID, vmName), err.Error())
		return
	}
	sess, _ := sessionFrom(r.Context())
	minimumRole, err := command.JobMinimumRole("vm-resource", "virsh", args)
	if err != nil || !command.RoleAllows(sess.User.Role, minimumRole) {
		s.redirectError(w, r, vmRedirect(host.ID, vmName), "当前角色无权执行资源调优")
		return
	}
	jobID, err := s.enqueueCommand(r, sess.User, host.ID, "vm-resource", label, "virsh", args, "", boundedOperationTimeout(s.cfg.MaxTimeout, 120))
	if err != nil {
		s.redirectError(w, r, vmRedirect(host.ID, vmName), "无法提交资源调整")
		return
	}
	// #nosec G710 -- jobID is generated by the enqueue path and the destination is a local fixed prefix.
	http.Redirect(w, r, "/jobs/"+jobID, http.StatusSeeOther)
}

func readableStats(values map[string]string) []kvRow {
	labels := map[string]string{"user": "用户态 CPU", "system": "内核态 CPU", "idle": "空闲 CPU", "iowait": "IO 等待", "total": "总内存", "free": "空闲内存", "buffers": "缓冲区", "cached": "缓存", "cpu model": "CPU 型号", "cpu(s)": "CPU 数量", "cpu frequency": "CPU 频率", "cpu socket(s)": "CPU 插槽", "core(s) per socket": "每插槽核心数", "thread(s) per core": "每核心线程数", "numa cell(s)": "NUMA 节点数", "memory size": "内存容量"}
	rows := make([]kvRow, 0, len(values))
	for key, value := range values {
		normalized := strings.ToLower(strings.Trim(strings.TrimSpace(key), ":"))
		if strings.Contains(normalized, "cpu.time") || strings.Contains(normalized, "cpu.user") || strings.Contains(normalized, "cpu.system") {
			continue
		}
		label, ok := labels[normalized]
		if !ok {
			label = strings.TrimSuffix(key, ":")
		}
		rows = append(rows, kvRow{Key: label, Value: readableStatValue(label, value)})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Key < rows[j].Key })
	return rows
}

func resourceSummary(cpu, memory map[string]string) []kvRow {
	cpuText := "不可用"
	if _, ok := statPercentPresent(cpu, "idle"); ok {
		idle, _ := statPercentPresent(cpu, "idle")
		usedCPU := 100 - idle
		if usedCPU < 0 {
			usedCPU = 0
		}
		if usedCPU > 100 {
			usedCPU = 100
		}
		cpuText = fmt.Sprintf("%.1f%%", usedCPU)
	}
	total, totalOK := statBytesPresent(memory, "total")
	free, freeOK := statBytesPresent(memory, "free")
	buffers, _ := statBytesPresent(memory, "buffers")
	cached, _ := statBytesPresent(memory, "cached")
	available := free + buffers + cached
	memoryText := "不可用"
	freeText := "不可用"
	if totalOK && freeOK && total >= available {
		memoryText = formatBytes(total-available) + " / " + formatBytes(total)
		freeText = formatBytes(available)
	}
	return []kvRow{{Key: "CPU 使用率", Value: cpuText}, {Key: "内存使用", Value: memoryText}, {Key: "可用内存", Value: freeText}}
}

func readableStatValue(key, value string) string {
	fields := strings.Fields(strings.TrimSpace(value))
	if len(fields) == 0 {
		return value
	}
	number, err := strconv.ParseUint(strings.ReplaceAll(fields[0], ",", ""), 10, 64)
	if err != nil {
		return value
	}
	unit := ""
	if len(fields) > 1 {
		unit = fields[1]
	}
	lowered := strings.ToLower(key + " " + unit)
	switch {
	case strings.Contains(lowered, "kib"):
		return formatBytes(number * 1024)
	case strings.Contains(lowered, "mhz"):
		if number >= 1000 {
			return fmt.Sprintf("%.2f GHz", float64(number)/1000)
		}
		return value
	default:
		return value
	}
}

func firstStat(values map[string]string, key string) string {
	for _, candidate := range []string{key, key + ":"} {
		if value, ok := values[candidate]; ok {
			return value
		}
	}
	return ""
}

func statPercentPresent(values map[string]string, key string) (float64, bool) {
	raw := strings.TrimSpace(firstStat(values, key))
	if raw == "" {
		return 0, false
	}
	number, err := strconv.ParseFloat(strings.TrimSuffix(raw, "%"), 64)
	if err != nil {
		return 0, false
	}
	return number, true
}

func statBytesPresent(values map[string]string, key string) (uint64, bool) {
	fields := strings.Fields(firstStat(values, key))
	if len(fields) == 0 {
		return 0, false
	}
	number, err := strconv.ParseFloat(fields[0], 64)
	if err != nil || number < 0 {
		return 0, false
	}
	return uint64(number * 1024), true
}

func batchSnapshotName(value string) (string, error) {
	name := strings.TrimSpace(value)
	if name == "" {
		name = "batch"
	}
	if err := command.ValidateActionOperandPublic(name); err != nil {
		return "", err
	}
	return name, nil
}

func batchSnapshotTaken(items []libvirt.Snapshot, name string) bool {
	return knownSnapshot(items, name)
}

// batchVMsGranted reports whether every name may be changed. A host with any
// VM assignment only covers the named VMs. A host or account with none keeps
// the default visibility already checked at host scope.
func batchVMsGranted(hostID string, names []string, access []store.VMAccess) bool {
	for _, name := range names {
		if !vmGrantCovers(hostID, name, access) {
			return false
		}
	}
	return true
}

func batchArgs(action, name, snapshot, target string) ([]string, bool, error) {
	switch action {
	case "snapshot":
		snapshot = strings.TrimSpace(snapshot)
		if snapshot == "" {
			snapshot = "batch"
		}
		return actionArgs("snapshot-create", name, snapshot)
	case "snapshot-delete":
		return actionArgs("snapshot-delete", name, snapshot)
	case "backup":
		return actionArgs("backup-create", name, snapshot)
	case "backup-delete":
		return actionArgs("backup-delete", name, snapshot)
	case "delete":
		return actionArgs("undefine", name, "")
	case "migrate":
		target = strings.TrimSpace(target)
		args, err := migrationArgs(name, target, "", false)
		if err != nil {
			return nil, true, err
		}
		return args, true, nil
	default:
		return actionArgs(action, name, "")
	}
}

func parseCurrentVCPUs(value string) (int, bool) {
	count, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || count < 1 || count > 1024 {
		return 0, false
	}
	return count, true
}
