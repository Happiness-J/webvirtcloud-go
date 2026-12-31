package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"webvirtcloud-go/internal/auth"
	"webvirtcloud-go/internal/command"
	consolepkg "webvirtcloud-go/internal/console"
	"webvirtcloud-go/internal/id"
	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
	"webvirtcloud-go/internal/webhook"
)

func enqueueFailureMessage(err error) (string, bool) {
	if errors.Is(err, store.ErrJobQuotaExceeded) {
		return "排队或运行中的任务已达上限，请稍后重试", true
	}
	return "", false
}

// disabledEnqueueMessage keeps a disabled-host refusal distinct from a queue
// or database failure. The store returns a plain Chinese error, so matching
// the stable phrase is the boundary between those two outcomes.
func disabledEnqueueMessage(err error) string {
	if err == nil || !strings.Contains(err.Error(), "主机已禁用") {
		return ""
	}
	return "主机已禁用，启用后才能创建或操作虚拟机。这不是任务队列故障。"
}

func (s *Server) enqueueCommand(r *http.Request, user store.User, hostID, kind, label, tool string, args []string, stdin string, timeoutSeconds int) (string, error) {
	host, target, err := s.commandTarget(r.Context(), hostID)
	if err != nil {
		s.logRequestError(r, "resolve command target", err)
		if hostDisabled(err) {
			return "", err
		}
		return "", fmt.Errorf("无法读取主机连接配置，请稍后重试")
	}
	if err := target.Supports(tool); err != nil {
		return "", err
	}
	if target.LocalToolAvailable() && !s.runner.ToolAvailable(tool) {
		return "", fmt.Errorf("执行目标 %s 上未安装工具 %s", target.Label, tool)
	}
	readOnly, _ := command.Classify(tool, args)
	if err := s.runner.Validate(target.Request(tool, args, stdin, readOnly, time.Duration(timeoutSeconds)*time.Second)); err != nil {
		s.logRequestError(r, "validate queued command", err)
		return "", fmt.Errorf("命令参数无效，请检查后重试")
	}
	sensitive, sensitiveReason := false, ""
	if kind == "command" {
		sensitive, sensitiveReason = command.Sensitive(tool, args)
	}
	if sensitive && user.Role != "admin" {
		return "", fmt.Errorf("敏感命令仅允许管理员执行")
	}
	maxSeconds := int(s.cfg.MaxTimeout.Seconds())
	if timeoutSeconds < 10 {
		timeoutSeconds = 10
	}
	if timeoutSeconds > maxSeconds {
		return "", fmt.Errorf("超时不能超过 %d 秒", maxSeconds)
	}
	argsJSON, err := json.Marshal(args)
	if err != nil {
		return "", err
	}
	auditLabel := truncateRunes(label, 180)
	if sensitive {
		auditLabel = tool + " [敏感参数已隐藏]"
	}
	jobID := id.New("job")
	job := store.Job{
		ID: jobID, UserID: user.ID, HostID: host.ID, Kind: kind, Label: auditLabel,
		Tool: tool, ArgsJSON: string(argsJSON), Stdin: stdin, ReadOnly: readOnly,
		TimeoutSeconds: timeoutSeconds, Sensitive: sensitive,
		ExpectedHostURICiphertext: host.URICiphertext,
	}
	if err := s.db.EnqueueJob(r.Context(), job); err != nil {
		if message, ok := enqueueFailureMessage(err); ok {
			if errors.Is(err, store.ErrJobQuotaExceeded) {
				s.logRequestError(r, "enqueue job quota", err)
			}
			return "", fmt.Errorf("%s", message)
		}
		if errors.Is(err, store.ErrHostChanged) {
			return "", fmt.Errorf("主机连接配置在提交期间发生变化，请重新提交")
		}
		var duplicate *store.DuplicateJobError
		if errors.As(err, &duplicate) {
			s.audit.Record(r.Context(), store.Audit{
				ActorID: user.ID, ActorName: user.Username, Action: "job.enqueue_deduped", HostID: hostID,
				RemoteIP: s.clientIP(r), Detail: map[string]any{
					"job_id": duplicate.ExistingID, "kind": kind, "tool": tool, "sensitive": sensitive,
				},
			})
			return duplicate.ExistingID, nil
		}
		if message := disabledEnqueueMessage(err); message != "" {
			return "", fmt.Errorf("%s", message)
		}
		s.logRequestError(r, "enqueue job", err)
		return "", fmt.Errorf("无法创建任务，请稍后重试")
	}
	s.audit.Record(r.Context(), store.Audit{
		ActorID: user.ID, ActorName: user.Username, Action: "job.enqueue", HostID: hostID,
		RemoteIP: s.clientIP(r), Detail: map[string]any{
			"job_id": jobID, "kind": kind, "tool": tool, "read_only": readOnly,
			"label": auditLabel, "sensitive": sensitive, "sensitive_reason": sensitiveReason,
		},
	})
	if s.hooks != nil && !readOnly {
		vm := ""
		if len(args) > 1 {
			vm = args[1]
		}
		s.hooks.Send(webhook.Event{Action: "job.accepted", Actor: user.Username, HostID: hostID, VM: vm, JobID: jobID, Detail: map[string]any{"kind": kind, "tool": tool, "label": auditLabel}})
	}
	return jobID, nil
}

func (s *Server) commandTarget(ctx context.Context, hostID string) (store.Host, command.Target, error) {
	if strings.TrimSpace(hostID) == "" {
		return store.Host{}, command.Target{}, fmt.Errorf("所有命令都必须绑定一台主机")
	}
	host, err := s.db.GetHost(ctx, hostID)
	if err != nil {
		return store.Host{}, command.Target{}, fmt.Errorf("读取主机连接信息失败: %w", err)
	}
	if !host.Enabled {
		return store.Host{}, command.Target{}, fmt.Errorf("主机已禁用，启用后才能创建或操作虚拟机。这不是任务队列故障。")
	}
	uri, err := libvirt.DecryptURI(s.cipher, host)
	if err != nil {
		return store.Host{}, command.Target{}, fmt.Errorf("读取主机连接信息失败: %w", err)
	}
	target, err := command.ResolveTarget(uri)
	if err != nil {
		return store.Host{}, command.Target{}, fmt.Errorf("解析主机执行目标失败: %w", err)
	}
	return host, target, nil
}

func snapshotCreateArgs(vm, snapshot, state string, agentOnline bool) []string {
	args := []string{"snapshot-create-as", vm, snapshot}
	if state == "running" && agentOnline {
		args = append(args, "--quiesce")
	}
	return args
}

func externalSnapshotCreateArgs(vm, snapshot string, disks []libvirt.BlockDevice, directory string) ([]string, error) {
	if err := command.ValidateActionOperandPublic(snapshot); err != nil {
		return nil, fmt.Errorf("恢复点名称无效")
	}
	directory = strings.TrimRight(directory, "/")
	if directory == "" || !strings.HasPrefix(directory, "/") || strings.Contains(directory, "..") {
		return nil, fmt.Errorf("外部快照目录无效")
	}
	args := []string{"snapshot-create-as", vm, snapshot, "--disk-only", "--atomic"}
	count := 0
	for _, disk := range disks {
		if disk.Device != "disk" || (disk.Type != "file" && disk.Type != "block") || disk.Source == "" || disk.Source == "-" {
			continue
		}
		if err := command.ValidateDiskTargetPublic(disk.Target); err != nil {
			return nil, fmt.Errorf("外部快照磁盘目标无效")
		}
		file := directory + "/" + snapshot + "-" + disk.Target + ".qcow2"
		args = append(args, "--diskspec", disk.Target+",snapshot=external,file="+file)
		count++
	}
	if count == 0 {
		return nil, fmt.Errorf("没有可做外部快照的磁盘")
	}
	return args, nil
}

func externalSnapshotFileExists(directory string, files []string) (bool, error) {
	directory = filepath.Clean(directory)
	root, err := os.OpenRoot(directory)
	if err != nil {
		return false, err
	}
	defer root.Close()
	for _, file := range files {
		name := filepath.Base(file)
		if name == "." || name == ".." || strings.Contains(name, "/") || filepath.Clean(file) != filepath.Join(directory, name) {
			return false, fmt.Errorf("外部快照路径无效")
		}
		found, openErr := root.Open(name)
		if openErr == nil {
			closeErr := found.Close()
			if closeErr != nil {
				return false, closeErr
			}
			return true, nil
		}
		if !os.IsNotExist(openErr) {
			return false, openErr
		}
	}
	return false, nil
}

func snapshotKind(snapshots []libvirt.Snapshot, name string) string {
	for _, snapshot := range snapshots {
		if snapshot.Name == name {
			return snapshot.Kind
		}
	}
	return ""
}

func externalSnapshotFiles(snapshot string, disks []libvirt.BlockDevice, directory string) ([]string, error) {
	args, err := externalSnapshotCreateArgs("vm", snapshot, disks, directory)
	if err != nil {
		return nil, err
	}
	var files []string
	for i := 0; i < len(args)-1; i++ {
		if args[i] != "--diskspec" {
			continue
		}
		_, file, ok := strings.Cut(args[i+1], ",file=")
		if !ok || file == "" {
			return nil, fmt.Errorf("外部快照路径无效")
		}
		files = append(files, file)
	}
	return files, nil
}

// undefineArgs builds a confirmed domain deletion. --nvram removes
// /domain/os/nvram when that file exists. libvirt ignores the flag when
// the domain has no NVRAM, so a BIOS guest is unchanged. Disks are removed
// only when the caller explicitly confirmed storage deletion.
func undefineArgs(vm string, deleteStorage bool) []string {
	args := []string{"undefine", vm, "--snapshots-metadata", "--checkpoints-metadata", "--nvram"}
	if deleteStorage {
		args = append(args, "--remove-all-storage")
	}
	return args
}

func actionArgs(action, vm, snapshot string) ([]string, bool, error) {
	switch action {
	case "start":
		return []string{"start", vm}, false, nil
	case "shutdown":
		return []string{"shutdown", vm}, false, nil
	case "reboot":
		return []string{"reboot", vm}, true, nil
	case "destroy":
		return []string{"destroy", vm}, true, nil
	case "suspend":
		return []string{"suspend", vm}, true, nil
	case "resume":
		return []string{"resume", vm}, false, nil
	case "managed-save":
		return []string{"managedsave", vm}, true, nil
	case "managed-start":
		// virsh start restores a managed save when one exists and has no --managed flag.
		return []string{"start", vm}, false, nil
	case "autostart-on":
		return []string{"autostart", vm}, false, nil
	case "autostart-off":
		return []string{"autostart", "--disable", vm}, false, nil
	case "undefine":
		return undefineArgs(vm, false), true, nil
	case "clone":
		return nil, false, fmt.Errorf("克隆参数由专用流程生成")
	case "migrate":
		return nil, true, fmt.Errorf("迁移参数由专用流程生成")
	case "usb-detach":
		if err := command.ValidateDiskTargetPublic(snapshot); err != nil {
			return nil, false, err
		}
		return []string{"detach-disk", vm, snapshot, "--live"}, true, nil
	case "guest-fsfreeze", "guest-fsthaw":
		commandName := "domfsfreeze"
		if action == "guest-fsthaw" {
			commandName = "domfsthaw"
		}
		return []string{commandName, vm}, action == "guest-fsfreeze", nil
	case "snapshot-create", "snapshot-revert", "snapshot-delete", "backup-create", "backup-restore", "backup-delete":
		if err := command.ValidateActionOperandPublic(snapshot); err != nil {
			return nil, false, fmt.Errorf("恢复点名称无效")
		}
		switch action {
		case "snapshot-create":
			return snapshotCreateArgs(vm, snapshot, "", false), false, nil
		case "snapshot-create-external":
			return nil, false, fmt.Errorf("外部快照参数由专用流程生成")
		case "snapshot-revert":
			return []string{"snapshot-revert", vm, snapshot}, true, nil
		case "snapshot-delete":
			return []string{"snapshot-delete", vm, snapshot}, true, nil
		case "backup-create":
			return []string{"checkpoint-create-as", vm, "--name", snapshot}, false, nil
		case "backup-delete":
			return []string{"checkpoint-delete", vm, snapshot}, true, nil
		default:
			return nil, true, fmt.Errorf("增量检查点不能直接恢复整机，请使用快照恢复")
		}
	default:
		return nil, false, fmt.Errorf("未知操作")
	}
}

func diskSourceUsed(devices []libvirt.BlockDevice, source string) bool {
	source = strings.TrimSpace(source)
	for _, device := range devices {
		if strings.EqualFold(device.Device, "disk") && strings.TrimSpace(device.Source) == source {
			return true
		}
	}
	return false
}

func nextDiskTarget(devices []libvirt.BlockDevice) (string, error) {
	used := make(map[string]bool, len(devices))
	for _, device := range devices {
		used[strings.ToLower(device.Target)] = true
	}
	for letter := byte('a'); letter <= byte('z'); letter++ {
		target := "sd" + string(letter)
		if !used[target] {
			return target, nil
		}
	}
	return "", fmt.Errorf("客户机没有可用的 sd 盘符，请先在客户机内释放一个磁盘目标")
}

func (s *Server) vmAction(w http.ResponseWriter, r *http.Request) {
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
	if !s.hostVisibleOrDeny(w, r, host.ID) {
		return
	}
	if !s.vmVisibleOrDeny(w, r, host.ID, vmName) {
		return
	}
	sess, _ := sessionFrom(r.Context())
	action := r.Form.Get("action")
	if sess.User.Role == "desktop" {
		if action != "start" && action != "shutdown" {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), "桌面用户只能启动或正常关闭已授权虚拟机")
			return
		}
		allowed, accessErr := s.canUseConsole(r, host.ID, vmName)
		if accessErr != nil || !allowed {
			s.redirectError(w, r, "/vms", "当前账号没有该虚拟机的桌面授权")
			return
		}
	}
	operand := strings.TrimSpace(r.Form.Get("snapshot"))
	var args []string
	var stdin string
	var destructive bool
	tool := "virsh"
	kind := "vm-action"
	if action == "numa-bind" || action == "cpu-pin" {
		args, err = placementArgs(action, vmName, operand)
		if err != nil {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), err.Error())
			return
		}
	} else if action == "export" || action == "import" {
		var err error
		if action == "export" {
			args, err = exportArgs(vmName, operand)
		} else {
			args, err = importArgs(operand, vmName)
		}
		if err != nil {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), err.Error())
			return
		}
		if action == "import" {
			if reason := s.rejectImport(r.Context(), host.ID, operand, vmName); reason != "" {
				s.redirectError(w, r, vmRedirect(host.ID, vmName), reason)
				return
			}
		}
	} else if action == "clone" {
		linked := r.Form.Get("linked") == "yes"
		args, err = cloneArgs(vmName, operand, linked)
		if err != nil {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), err.Error())
			return
		}
	} else if action == "migrate" {
		bandwidth := strings.TrimSpace(r.Form.Get("bandwidth"))
		encrypted := r.Form.Get("encrypted") == "yes"
		target := strings.TrimSpace(r.Form.Get("target"))
		if target == "" {
			target = operand
		}
		args, err = migrationArgs(vmName, target, bandwidth, encrypted)
		if err != nil {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), err.Error())
			return
		}
		destructive = true
	} else if action == "disk-attach" || action == "disk-detach" || action == "nic-attach" || action == "nic-detach" || action == "cdrom-change" {
		detail, detailErr := s.libvirt.Detail(r.Context(), host.ID, vmName, false)
		if detailErr != nil {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), "无法读取虚拟机当前状态")
			return
		}
		if action == "cdrom-change" {
			if detail.Domain.State != "running" && detail.Domain.State != "shut off" {
				s.redirectError(w, r, vmRedirect(host.ID, vmName), "请在关机或运行中更换光盘")
				return
			}
		} else if detail.Domain.State != "running" && detail.Domain.State != "shut off" {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), "请在关机或运行中修改网卡和磁盘")
			return
		}
		if detail.Domain.State != "running" && action != "nic-attach" && action != "nic-detach" && action != "cdrom-change" {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), "热插拔只适用于正在运行的虚拟机")
			return
		}
		networks, _ := s.libvirt.ListNetworks(r.Context(), host.ID)
		networkNames := map[string]bool{}
		for _, network := range networks {
			if network.State == "active" {
				networkNames[network.Name] = true
			}
		}
		network := strings.TrimSpace(r.Form.Get("network"))
		if action == "nic-attach" && network != "user" && detail.Domain.State == "running" && !networkNames[network] {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), "只能连接到当前已启动的虚拟网络")
			return
		}
		if action == "nic-attach" && network != "user" && detail.Domain.State != "running" && !networkKnown(r, s, host.ID, network) {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), "虚拟网络不存在，或暂时无法读取网络清单。请到网络页确认后再挂接")
			return
		}
		media := strings.TrimSpace(r.Form.Get("media"))
		source := operand
		target := ""
		live := detail.Domain.State == "running"
		if action == "cdrom-change" || action == "disk-detach" {
			source = media
			target = operand
		}
		if action == "nic-detach" {
			network = strings.TrimSpace(r.Form.Get("kind"))
			target = strings.TrimSpace(r.Form.Get("mac"))
			if target == "" {
				target = operand
			}
		}
		args, err = hotplugArgs(action, vmName, source, network, target, live, detail.BlockList)
		if err == nil && (action == "nic-attach" || action == "nic-detach") && !live {
			kind := network
			name := network
			mac := ""
			if action == "nic-detach" {
				mac = target
				sourceName := ""
				for _, nic := range parseNICChoices(detail.Ifaces) {
					if strings.EqualFold(nic.MAC, mac) {
						kind, sourceName = nic.Kind, nic.Source
						break
					}
				}
				if sourceName == "" || (kind != "network" && kind != "user") {
					err = fmt.Errorf("只能断开虚拟网络或用户态网卡")
				}
				name = sourceName
			}
			if err == nil && action == "nic-attach" && network != "user" {
				kind = "network"
			}
			if err == nil && action == "nic-attach" && network == "user" {
				kind = "user"
				name = ""
			}
			if err == nil {
				stdin, err = nicDeviceXML(kind, name, mac)
			}
		}
		if err != nil {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), err.Error())
			return
		}
		destructive = action == "disk-detach" || action == "nic-detach"
	} else if action == "nic-advanced" {
		if detail, detailErr := s.libvirt.Detail(r.Context(), host.ID, vmName, false); detailErr != nil || detail.Domain.State != "shut off" {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), "请先关闭虚拟机再修改网卡")
			return
		}
		tool = "virt-xml"
		kind = "vm-nic"
		args, err = nicAdvancedArgs(vmName, operand, strings.TrimSpace(r.Form.Get("vlan")), strings.TrimSpace(r.Form.Get("vlan_mode")), strings.TrimSpace(r.Form.Get("mtu")), strings.TrimSpace(r.Form.Get("new_mac")), strings.TrimSpace(r.Form.Get("link")))
		if err != nil {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), err.Error())
			return
		}
	} else if action == "firewall-apply" {
		if detail, detailErr := s.libvirt.Detail(r.Context(), host.ID, vmName, false); detailErr != nil || detail.Domain.State != "shut off" {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), "请先关闭虚拟机再修改防火墙")
			return
		}
		tool = "virt-xml"
		kind = "vm-firewall"
		args, err = firewallArgs(vmName, operand, r.Form.Get("antispoof") == "yes")
		if err != nil {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), err.Error())
			return
		}
	} else if action == "gdb-enable" || action == "gdb-start" {
		if sess.User.Role != "admin" {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), "只有管理员可以开启 GDB 调试")
			return
		}
		port, portErr := gdbPort(r.Form.Get("gdb_port"))
		if portErr != nil {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), portErr.Error())
			return
		}
		detail, detailErr := s.libvirt.Detail(r.Context(), host.ID, vmName, false)
		if action == "gdb-start" {
			if detailErr != nil || detail.Domain.State != "shut off" {
				s.redirectError(w, r, vmRedirect(host.ID, vmName), "请先关闭虚拟机，再以暂停状态启动")
				return
			}
			tool = "virsh"
			kind = "vm-action"
			args = gdbStartArgs(vmName)
		} else {
			if detailErr != nil || detail.Domain.State != "shut off" {
				s.redirectError(w, r, vmRedirect(host.ID, vmName), "请先关闭虚拟机，再配置 GDB")
				return
			}
			tool = "virt-xml"
			kind = "vm-debug"
			args = gdbEnableArgs(vmName, port)
		}
	} else if action == "video-model" {
		detail, detailErr := s.libvirt.Detail(r.Context(), host.ID, vmName, true)
		if detailErr != nil || detail.Domain.State != "shut off" {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), "请先关闭虚拟机再修改显卡")
			return
		}
		graphics := "vnc"
		if strings.TrimSpace(r.Form.Get("video_model")) == "none" {
			graphics = "none"
		}
		for _, item := range libvirt.ParseGraphics(detail.XML) {
			if item.Type != "" {
				graphics = item.Type
			}
		}
		tool = "virt-xml"
		kind = "vm-video"
		vram, _ := strconv.Atoi(strings.TrimSpace(r.Form.Get("video_vram")))
		args, err = videoEditArgs(vmName, strings.TrimSpace(r.Form.Get("video_model")), vram, graphics)
		if err != nil {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), err.Error())
			return
		}
	} else if action == "disk-controller" {
		detail, detailErr := s.libvirt.Detail(r.Context(), host.ID, vmName, false)
		if detailErr != nil || detail.Domain.State != "shut off" {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), "请先关闭虚拟机再修改磁盘控制器")
			return
		}
		tool = "virt-xml"
		kind = "vm-disk-controller"
		queues, _ := strconv.Atoi(strings.TrimSpace(r.Form.Get("queues")))
		args, err = diskControllerArgs(vmName, operand, strings.TrimSpace(r.Form.Get("bus")), queues)
		if err != nil {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), err.Error())
			return
		}
	} else if action == "guest-profile" {
		detail, detailErr := s.libvirt.Detail(r.Context(), host.ID, vmName, false)
		if detailErr != nil || detail.Domain.State != "shut off" {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), "请先关闭虚拟机再应用优化配置")
			return
		}
		tool = "virt-xml"
		kind = "vm-profile"
		args, err = guestProfileArgs(vmName, strings.TrimSpace(r.Form.Get("profile")))
		if err != nil {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), err.Error())
			return
		}
	} else if action == "rng-add" || action == "rng-remove" || action == "watchdog-add" || action == "watchdog-remove" {
		detail, detailErr := s.libvirt.Detail(r.Context(), host.ID, vmName, false)
		if detailErr != nil || detail.Domain.State != "shut off" {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), "请先关闭虚拟机再修改虚拟设备")
			return
		}
		tool = "virt-xml"
		kind = "vm-device"
		switch action {
		case "rng-add":
			args, err = rngArgs(vmName, true)
		case "rng-remove":
			args, err = rngArgs(vmName, false)
		case "watchdog-add":
			args, err = watchdogArgs(vmName, strings.TrimSpace(r.Form.Get("watchdog")), true)
		default:
			args, err = watchdogArgs(vmName, "reset", false)
		}
		if err != nil {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), err.Error())
			return
		}
	} else if action == "nic-queues" || action == "disk-iotune" || action == "disk-discard" {
		detail, detailErr := s.libvirt.Detail(r.Context(), host.ID, vmName, false)
		if detailErr != nil || detail.Domain.State != "shut off" {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), "请先关闭虚拟机再保存性能配置")
			return
		}
		kind = "vm-performance"
		switch action {
		case "nic-queues":
			tool = "virt-xml"
			queues, _ := strconv.Atoi(strings.TrimSpace(r.Form.Get("queues")))
			args, err = nicQueueArgs(vmName, operand, queues)
		case "disk-discard":
			tool = "virt-xml"
			args, err = diskDiscardArgs(vmName, operand, strings.TrimSpace(r.Form.Get("discard")))
		default:
			tool = "virsh"
			args, err = diskTuneArgs(vmName, operand, strings.TrimSpace(r.Form.Get("read_bytes")), strings.TrimSpace(r.Form.Get("write_bytes")), strings.TrimSpace(r.Form.Get("read_iops")), strings.TrimSpace(r.Form.Get("write_iops")))
		}
		if err != nil {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), err.Error())
			return
		}
	} else if action == "boot-order" {
		detail, detailErr := s.libvirt.Detail(r.Context(), host.ID, vmName, false)
		if detailErr != nil || detail.Domain.State != "shut off" {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), "请先关闭虚拟机再修改启动顺序")
			return
		}
		inactiveXML, xmlErr := s.libvirt.DomainXML(r.Context(), host.ID, vmName)
		if xmlErr != nil {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), "无法确认启动顺序，本次没有提交")
			return
		}
		if bootOrderConflict(inactiveXML) {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), "这台虚拟机已经在磁盘或网卡上写了启动顺序。全局启动顺序会和它冲突，本次没有提交。请先去掉设备上的 boot order，再保存。")
			return
		}
		tool = "virt-xml"
		kind = "vm-boot"
		args, err = bootEditArgs(vmName, operand, r.Form.Get("menu"))
		if err == nil {
			var firmwareErr error
			args, firmwareErr = firmwareEditArgs(vmName, operand, r.Form.Get("menu"), r.Form.Get("firmware"), r.Form.Get("secure_boot"))
			if firmwareErr != nil {
				err = firmwareErr
			}
		}
		if err != nil {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), err.Error())
			return
		}
	} else if action == "hostdev-attach" || action == "hostdev-detach" {
		args, stdin, err = s.hostdevAction(r, host.ID, vmName, action, operand)
		if err != nil {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), err.Error())
			return
		}
		destructive = action == "hostdev-detach"
	} else if action == "usb-detach" {
		if err := command.ValidateDiskTargetPublic(operand); err != nil || !strings.HasPrefix(strings.ToLower(operand), "sd") {
			s.redirectError(w, r, "/hosts/"+host.ID+"/vms/"+url.PathEscape(vmName), "只能卸载 USB 数据盘")
			return
		}
		detail, detailErr := s.libvirt.Detail(r.Context(), host.ID, vmName, false)
		if detailErr != nil {
			s.redirectError(w, r, "/hosts/"+host.ID+"/vms/"+url.PathEscape(vmName), "无法读取虚拟机磁盘设备")
			return
		}
		if detail.Domain.State != "running" {
			s.redirectError(w, r, "/hosts/"+host.ID+"/vms/"+url.PathEscape(vmName), "USB 块设备只能从正在运行的虚拟机热卸载")
			return
		}
		if !diskTarget(detail.BlockList, operand) {
			s.redirectError(w, r, "/hosts/"+host.ID+"/vms/"+url.PathEscape(vmName), "所选磁盘目标不存在")
			return
		}
		args = []string{"detach-disk", vmName, operand, "--live"}
		destructive = true
	} else if action == "usb-attach" {
		if err := command.ValidateDevicePathPublic(operand); err != nil {
			s.redirectError(w, r, "/hosts/"+host.ID+"/vms/"+url.PathEscape(vmName), err.Error())
			return
		}
		detail, detailErr := s.libvirt.Detail(r.Context(), host.ID, vmName, false)
		if detailErr != nil {
			s.redirectError(w, r, "/hosts/"+host.ID+"/vms/"+url.PathEscape(vmName), "无法读取虚拟机磁盘设备")
			return
		}
		if detail.Domain.State != "running" {
			s.redirectError(w, r, "/hosts/"+host.ID+"/vms/"+url.PathEscape(vmName), "USB 块设备只能热挂载到正在运行的虚拟机")
			return
		}
		if diskSourceUsed(detail.BlockList, operand) {
			s.redirectError(w, r, "/hosts/"+host.ID+"/vms/"+url.PathEscape(vmName), "这个 USB 块设备已经挂在这台虚拟机上")
			return
		}
		target, targetErr := nextDiskTarget(detail.BlockList)
		if targetErr != nil {
			s.redirectError(w, r, "/hosts/"+host.ID+"/vms/"+url.PathEscape(vmName), targetErr.Error())
			return
		}
		args = []string{"attach-disk", vmName, operand, target, "--targetbus", "usb", "--live"}
	} else {
		if powerLifecycleAction(action) || action == "guest-fsfreeze" || action == "guest-fsthaw" {
			detail, detailErr := s.libvirt.Detail(r.Context(), host.ID, vmName, false)
			if detailErr != nil {
				s.redirectError(w, r, vmRedirect(host.ID, vmName), "无法确认虚拟机状态")
				return
			}
			if powerLifecycleAction(action) && !powerActionAllowed(action, detail.Domain.State) {
				s.redirectError(w, r, vmRedirect(host.ID, vmName), powerActionRejection(action, detail.Domain.State))
				return
			}
			if action == "guest-fsfreeze" || action == "guest-fsthaw" {
				if detail.Domain.State != "running" {
					s.redirectError(w, r, vmRedirect(host.ID, vmName), "客户机没有在运行，不能冻结或解冻文件系统。请先启动，再重试。当前定义没有被修改。")
					return
				}
				if _, agentErr := s.libvirt.GuestAgentInfo(r.Context(), host.ID, vmName); agentErr != nil {
					s.redirectError(w, r, vmRedirect(host.ID, vmName), "客户机代理没有响应，不能冻结或解冻文件系统。请先安装并启动 QEMU Guest Agent。当前定义没有被修改。")
					return
				}
			}
		}
		args, destructive, err = actionArgs(action, vmName, operand)
		if err == nil && action == "snapshot-delete" {
			snapshots, snapErr := s.libvirt.ListSnapshotNames(r.Context(), host.ID, vmName)
			if snapErr != nil {
				s.redirectError(w, r, vmRedirect(host.ID, vmName), "无法读取快照树，已拒绝删除")
				return
			}
			if childErr := snapshotDeleteError(snapshots, operand); childErr != nil {
				s.redirectError(w, r, vmRedirect(host.ID, vmName), childErr.Error())
				return
			}
		}
		if err == nil && (action == "backup-create" || action == "backup-delete") {
			detail, detailErr := s.libvirt.Detail(r.Context(), host.ID, vmName, false)
			if detailErr != nil {
				s.redirectError(w, r, vmRedirect(host.ID, vmName), "无法确认虚拟机状态，已拒绝检查点操作")
				return
			}
			if stateErr := checkpointActiveGuest(detail.Domain.State); stateErr != nil {
				s.redirectError(w, r, vmRedirect(host.ID, vmName), stateErr.Error())
				return
			}
			backups, backupErr := s.libvirt.ListBackups(r.Context(), host.ID, vmName)
			if backupErr != nil {
				s.redirectError(w, r, vmRedirect(host.ID, vmName), "无法读取检查点链，已拒绝操作")
				return
			}
			if action == "backup-create" && knownCheckpoint(backups, operand) {
				s.redirectError(w, r, vmRedirect(host.ID, vmName), "同名检查点已经存在，请换一个名称。现有检查点和磁盘都没有被修改。")
				return
			}
		}
		if err == nil && (action == "snapshot-create" || action == "snapshot-revert") {
			detail, detailErr := s.libvirt.Detail(r.Context(), host.ID, vmName, false)
			if detailErr != nil {
				s.redirectError(w, r, vmRedirect(host.ID, vmName), "无法确认虚拟机状态")
				return
			}
			if action == "snapshot-create" && knownSnapshot(detail.Snapshots, operand) {
				s.redirectError(w, r, vmRedirect(host.ID, vmName), "同名快照已经存在，请换一个名称。现有快照和磁盘都没有被修改。")
				return
			}
			if action == "snapshot-revert" {
				if !knownSnapshot(detail.Snapshots, operand) {
					s.redirectError(w, r, vmRedirect(host.ID, vmName), "快照不存在，没有提交恢复。虚拟机和磁盘都没有被修改。")
					return
				}
				kind := snapshotKind(detail.Snapshots, operand)
				if kind == "external" && (detail.Domain.State == "running" || detail.Domain.State == "paused") {
					s.redirectError(w, r, vmRedirect(host.ID, vmName), "外部磁盘快照没有内存状态。请先关闭虚拟机，再恢复磁盘。")
					return
				}
				if revertErr := snapshotRevertError(detail.Snapshots, operand); revertErr != nil {
					s.redirectError(w, r, vmRedirect(host.ID, vmName), revertErr.Error())
					return
				}
				if kind != "external" {
					backups, backupErr := s.libvirt.ListBackups(r.Context(), host.ID, vmName)
					if backupErr != nil {
						s.redirectError(w, r, vmRedirect(host.ID, vmName), "无法读取检查点链，已拒绝恢复。虚拟机和磁盘都没有被修改。")
						return
					}
					if len(backups) > 0 {
						s.redirectError(w, r, vmRedirect(host.ID, vmName), "不能恢复内部快照：磁盘上仍有增量检查点。检查点位图会挡住回滚。请先删除检查点后再恢复。虚拟机和磁盘都没有被修改。")
						return
					}
				}
			} else if r.Form.Get("snapshot_kind") == "external" {
				if detail.Domain.State == "running" || detail.Domain.State == "paused" {
					s.redirectError(w, r, vmRedirect(host.ID, vmName), "外部磁盘快照请先关闭虚拟机。运行中创建外部快照会切换活动磁盘，本面板不提供。")
					return
				}
				if detail.Domain.State != "shut off" {
					s.redirectError(w, r, vmRedirect(host.ID, vmName), "外部磁盘快照只适用于已关闭的虚拟机")
					return
				}
				_, target, targetErr := s.commandTarget(r.Context(), host.ID)
				if targetErr != nil || target.Kind != command.TargetLocal {
					s.redirectError(w, r, vmRedirect(host.ID, vmName), "外部磁盘快照只适用于面板本机上的虚拟机")
					return
				}
				directory, dirErr := s.libvirt.DefaultPoolPath(r.Context(), host.ID)
				if dirErr != nil || strings.TrimSpace(directory) == "" {
					s.redirectError(w, r, vmRedirect(host.ID, vmName), "无法读取默认存储池，不能创建外部快照")
					return
				}
				files, fileErr := externalSnapshotFiles(operand, detail.BlockList, directory)
				if fileErr != nil {
					s.redirectError(w, r, vmRedirect(host.ID, vmName), fileErr.Error())
					return
				}
				if exists, existsErr := externalSnapshotFileExists(directory, files); existsErr != nil {
					s.redirectError(w, r, vmRedirect(host.ID, vmName), "无法确认外部快照文件是否已存在")
					return
				} else if exists {
					s.redirectError(w, r, vmRedirect(host.ID, vmName), "外部快照文件已存在，请换一个快照名称")
					return
				}
				args, err = externalSnapshotCreateArgs(vmName, operand, detail.BlockList, directory)
				if err != nil {
					s.redirectError(w, r, vmRedirect(host.ID, vmName), err.Error())
					return
				}
			} else if strings.TrimSpace(r.Form.Get("snapshot_kind")) != "" && r.Form.Get("snapshot_kind") != "internal" {
				s.redirectError(w, r, vmRedirect(host.ID, vmName), "快照类型无效")
				return
			} else {
				_, agentErr := s.libvirt.GuestAgentInfo(r.Context(), host.ID, vmName)
				args = snapshotCreateArgs(vmName, operand, detail.Domain.State, agentErr == nil)
			}
		}
		if err != nil {
			s.redirectError(w, r, "/hosts/"+host.ID+"/vms/"+url.PathEscape(vmName), err.Error())
			return
		}
	}
	if action == "clone" || action == "migrate" {
		detail, detailErr := s.libvirt.Detail(r.Context(), host.ID, vmName, false)
		if detailErr != nil {
			s.redirectError(w, r, "/hosts/"+host.ID+"/vms/"+url.PathEscape(vmName), "无法确认虚拟机状态")
			return
		}
		if action == "clone" && detail.Domain.State != "shut off" {
			s.redirectError(w, r, "/hosts/"+host.ID+"/vms/"+url.PathEscape(vmName), "请先关闭虚拟机再克隆，避免复制到不一致的磁盘")
			return
		}
		if action == "clone" {
			if taken, takenErr := s.cloneNameTaken(r.Context(), host.ID, operand); takenErr != nil {
				s.redirectError(w, r, "/hosts/"+host.ID+"/vms/"+url.PathEscape(vmName), "无法确认克隆名称是否已被占用")
				return
			} else if taken {
				s.redirectError(w, r, "/hosts/"+host.ID+"/vms/"+url.PathEscape(vmName), "这个名称已经有虚拟机。请换一个名称。原虚拟机和它的磁盘没有被修改。")
				return
			}
		}
		if action == "migrate" && detail.Domain.State != "running" && detail.Domain.State != "paused" {
			s.redirectError(w, r, "/hosts/"+host.ID+"/vms/"+url.PathEscape(vmName), "在线迁移只适用于运行中或已挂起的虚拟机")
			return
		}
		if action == "migrate" {
			check := s.migrationPrecheck(r, host.ID, detail.BlockList)
			if !check.OK {
				s.redirectError(w, r, "/hosts/"+host.ID+"/vms/"+url.PathEscape(vmName), "迁移前检查未通过，请先处理阻断项")
				return
			}
		}
		if action == "clone" {
			tool = "virt-clone"
			kind = "vm-clone"
		}
	}
	if destructive && r.Form.Get("confirm") != "yes" {
		s.redirectError(w, r, "/hosts/"+host.ID+"/vms/"+url.PathEscape(vmName), "该操作需要显式确认")
		return
	}
	if action == "undefine" && r.Form.Get("confirm_name") != vmName {
		s.redirectError(w, r, "/hosts/"+host.ID+"/vms/"+url.PathEscape(vmName), "删除虚拟机时必须输入完整虚拟机名称")
		return
	}
	if action == "undefine" {
		detail, detailErr := s.libvirt.Detail(r.Context(), host.ID, vmName, false)
		if detailErr != nil {
			s.redirectError(w, r, "/hosts/"+host.ID+"/vms/"+url.PathEscape(vmName), "无法确认虚拟机状态，已拒绝删除")
			return
		}
		if !vmStoppedForDelete(detail.Domain.State) {
			s.redirectError(w, r, "/hosts/"+host.ID+"/vms/"+url.PathEscape(vmName), "请先关闭虚拟机再删除定义。当前是"+vmStateLabel(detail.Domain.State)+"，这个状态下删除只会卸掉持久配置，虚拟机仍会继续存在。")
			return
		}
		protected, protectErr := s.vmDeleteProtected(r.Context(), host.ID, vmName)
		if protectErr != nil {
			s.redirectError(w, r, "/hosts/"+host.ID+"/vms/"+url.PathEscape(vmName), "无法确认防删锁")
			return
		}
		if protected {
			s.redirectError(w, r, "/hosts/"+host.ID+"/vms/"+url.PathEscape(vmName), "虚拟机已开启防删锁，请先在详情页关闭后再删除")
			return
		}
	}
	if action == "export" {
		if reason := s.writeRedactedExport(r.Context(), host.ID, vmName, operand); reason != "" {
			s.redirectError(w, r, vmRedirect(host.ID, vmName), reason)
			return
		}
		http.Redirect(w, r, flashURL(vmRedirect(host.ID, vmName), "定义已导出，图形口令已去除", "ok"), http.StatusSeeOther)
		return
	}
	label := fmt.Sprintf("%s: %s", vmName, action)
	if action == "undefine" {
		switch strings.TrimSpace(r.Form.Get("remove_storage")) {
		case "", "no":
		case "yes":
			args = undefineArgs(vmName, true)
			label = fmt.Sprintf("%s: %s（同时删除磁盘）", vmName, action)
		default:
			s.redirectError(w, r, "/hosts/"+host.ID+"/vms/"+url.PathEscape(vmName), "磁盘处理方式无效")
			return
		}
	}
	timeout := 300
	if action == "clone" || action == "migrate" {
		timeout = 3600
	}
	if deviceEditAction(action) {
		timeout = boundedOperationTimeout(s.cfg.MaxTimeout, 120)
	}
	minimumRole, err := command.JobMinimumRole(kind, tool, args)
	if err != nil {
		s.redirectError(w, r, "/hosts/"+host.ID+"/vms/"+url.PathEscape(vmName), err.Error())
		return
	}
	if !command.RoleAllows(sess.User.Role, minimumRole) {
		s.redirectError(w, r, "/hosts/"+host.ID+"/vms/"+url.PathEscape(vmName), "当前角色无权执行该操作")
		return
	}
	jobID, err := s.enqueueCommand(r, sess.User, host.ID, kind, label, tool, args, stdin, timeout)
	if err != nil {
		s.redirectError(w, r, "/hosts/"+host.ID+"/vms/"+url.PathEscape(vmName), err.Error())
		return
	}
	// #nosec G710 -- jobID is generated by the enqueue path and the destination is a local fixed prefix.
	http.Redirect(w, r, "/jobs/"+jobID, http.StatusSeeOther)
}

func (s *Server) rejectImport(ctx context.Context, hostID, dir, name string) string {
	if taken, err := s.cloneNameTaken(ctx, hostID, name); err != nil {
		return "无法确认这个名称是否已被占用"
	} else if taken {
		return "这个名称已经有虚拟机。请换一个名称。原虚拟机和它的磁盘没有被修改。"
	}
	if _, err := transferXMLPath(dir, name); err != nil {
		return "导入参数无效"
	}
	raw, err := readTransferXML(dir, name)
	if err != nil {
		return "找不到要导入的虚拟机定义"
	}
	if len(raw) > 1<<20 {
		return "导入的虚拟机定义过大"
	}
	if err := inspectImportXML(string(raw), name); err != nil {
		return err.Error()
	}
	return ""
}

func (s *Server) writeRedactedExport(ctx context.Context, hostID, name, dir string) string {
	if !validTransferDir(dir) {
		return "导出目录无效"
	}
	xmlText, err := s.libvirt.DomainXML(ctx, hostID, name)
	if err != nil {
		return "无法读取虚拟机定义"
	}
	redacted, err := redactExportXML(xmlText)
	if err != nil {
		return err.Error()
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "无法创建导出目录"
	}
	if err := writeTransferXML(dir, name, []byte(redacted)); err != nil {
		return "无法写入导出的虚拟机定义"
	}
	return ""
}

func deviceEditAction(action string) bool {
	switch action {
	case "disk-attach", "disk-detach", "nic-attach", "nic-detach", "cdrom-change", "video-model":
		return true
	default:
		return false
	}
}

func (s *Server) cloneNameTaken(ctx context.Context, hostID, name string) (bool, error) {
	if err := libvirt.ValidateName(name); err != nil {
		return false, err
	}
	_, err := s.libvirt.DomainInfo(ctx, hostID, name)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, libvirt.ErrDomainNotFound) {
		return false, nil
	}
	return false, err
}

func (s *Server) commandPage(w http.ResponseWriter, r *http.Request) {
	host, target, err := s.commandTarget(r.Context(), r.PathValue("id"))
	if err != nil {
		if store.IsNotFound(err) {
			s.renderError(w, r, http.StatusNotFound, "主机不存在", "该主机配置不存在或已被删除。")
			return
		}
		s.logRequestError(r, "load command host", err)
		s.renderError(w, r, http.StatusBadRequest, "无法加载主机", "无法读取主机连接配置，请检查主机设置或查看服务日志。")
		return
	}
	discovery := s.commandDiscovery(r.Context(), target)
	tools := s.toolsForTarget(target, discovery)
	capabilities := make([]command.ToolCapability, 0, len(tools))
	for _, tool := range tools {
		capability := discovery.Tools[tool.Name]
		capability.Name = tool.Name
		if !tool.Available && capability.Error == "" {
			capability.Error = "执行目标未安装"
		}
		if err := target.Supports(tool.Name); err != nil && capability.Error == "" {
			capability.Error = err.Error()
		}
		capabilities = append(capabilities, capability)
	}
	s.render(w, r, "command_center", pageData{Title: "命令中心", Nav: "hosts", Data: map[string]any{
		"Host": host, "Target": commandTargetViewFor(target), "Tools": tools, "Capabilities": capabilities,
		"Total": len(command.Catalog()), "MaxTimeoutSeconds": int(s.cfg.MaxTimeout.Seconds()),
	}})
}

func (s *Server) commandCatalogAPI(w http.ResponseWriter, r *http.Request) {
	_, target, err := s.commandTarget(r.Context(), r.PathValue("id"))
	if err != nil {
		if store.IsNotFound(err) {
			writeJSONError(w, http.StatusNotFound, "host not found")
		} else {
			s.logRequestError(r, "load command catalog host", err)
			writeJSONError(w, http.StatusBadRequest, "host configuration unavailable")
		}
		return
	}
	discovery := s.commandDiscovery(r.Context(), target)
	items := command.ApplyDiscovery(command.Catalog(), discovery)
	for i := range items {
		item := &items[i]
		if err := target.Supports(item.Tool); err != nil {
			item.ToolAvailable = false
			item.ProbeState = "unsupported"
			item.UnavailableReason = err.Error()
			continue
		}
		if item.ToolAvailable {
			continue
		}
		switch target.Kind {
		case command.TargetSSH:
			item.UnavailableReason = "目标主机 " + target.Label + " 的 PATH 中未安装 " + item.Tool + "。"
		default:
			item.UnavailableReason = "执行目标 " + target.Label + " 上未安装 " + item.Tool + "。"
		}
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"items":       items,
		"discovery":   discovery,
		"target":      commandTargetViewFor(target),
		"catalogSize": len(items),
	})
}

type commandTargetView struct {
	Kind        string `json:"kind"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Remote      bool   `json:"remote"`
}

func commandTargetViewFor(target command.Target) commandTargetView {
	view := commandTargetView{Kind: string(target.Kind), Label: target.Label, Remote: target.SSH != nil}
	switch target.Kind {
	case command.TargetSSH:
		view.Description = "所有命令通过加固 OpenSSH 在目标 KVM 物理机执行；libvirt 工具使用目标机上的 qemu:/// URI，不会嵌套 SSH。"
	case command.TargetLibvirt:
		view.Description = "libvirt 感知工具由面板本机通过 --connect 管理远程 libvirt；独立 QEMU 工具需要 qemu+ssh 主机配置。"
	default:
		view.Description = "命令在运行面板服务的本机执行。"
	}
	return view
}

func (s *Server) commandDiscovery(ctx context.Context, target command.Target) command.Discovery {
	key := commandDiscoveryKey(target)
	s.catalogMu.Lock()
	if s.catalogCache == nil {
		s.catalogCache = make(map[string]*commandDiscoveryEntry)
	}
	entry := s.catalogCache[key]
	if entry != nil && !entry.cachedAt.IsZero() && time.Since(entry.cachedAt) < 5*time.Minute {
		cached := entry.discovery
		s.catalogMu.Unlock()
		return cached
	}
	if entry != nil && entry.inFlight != nil {
		wait := entry.inFlight
		stale := entry.discovery
		s.catalogMu.Unlock()
		select {
		case <-wait:
			s.catalogMu.Lock()
			result := s.catalogCache[key].discovery
			s.catalogMu.Unlock()
			return result
		case <-ctx.Done():
			if stale.Tools != nil {
				return stale
			}
			return command.Discovery{Tools: make(map[string]command.ToolCapability)}
		}
	}
	if entry == nil {
		entry = &commandDiscoveryEntry{}
		s.catalogCache[key] = entry
	}
	wait := make(chan struct{})
	entry.inFlight = wait
	s.catalogMu.Unlock()

	discovery, cacheable := s.probeCommandDiscovery(target)

	s.catalogMu.Lock()
	if cacheable {
		entry.discovery = discovery
		entry.cachedAt = time.Now()
	}
	result := discovery
	if !cacheable && entry.discovery.Tools != nil {
		result = entry.discovery
	}
	entry.inFlight = nil
	close(wait)
	s.catalogMu.Unlock()
	return result
}

func (s *Server) probeCommandDiscovery(target command.Target) (discovery command.Discovery, cacheable bool) {
	defer func() {
		if recovered := recover(); recovered != nil {
			discovery = command.Discovery{Tools: make(map[string]command.ToolCapability)}
			cacheable = false
			if s.log != nil {
				s.log.Error("command discovery panicked", "target", target.Label,
					"panic", fmt.Sprint(recovered), "stack", string(debug.Stack()))
			}
		}
	}()

	probeCtx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	if target.SSH != nil {
		var err error
		discovery, err = command.DiscoverRemote(probeCtx, s.runner, *target.SSH, 4*time.Second)
		return discovery, err == nil
	}
	discovery = command.Discover(probeCtx, s.runner)
	return discovery, probeCtx.Err() == nil && s.discoveryCacheable(discovery)
}

func commandDiscoveryKey(target command.Target) string {
	if target.SSH == nil {
		return string(target.Kind) + "|" + target.ConnectURI
	}
	return "ssh|" + target.SSH.Destination() + "|" + strconv.Itoa(target.SSH.Port) + "|" +
		target.SSH.KeyFile + "|" + target.SSH.KnownHosts + "|" + target.ConnectURI
}

func (s *Server) toolsForTarget(target command.Target, discovery command.Discovery) []command.Tool {
	tools := s.runner.Tools()
	for i := range tools {
		tool := &tools[i]
		if target.SSH != nil {
			tool.Available = discovery.Tools[tool.Name].Available
			tool.Path = "目标主机 PATH"
		}
		if err := target.Supports(tool.Name); err != nil {
			tool.Available = false
		}
	}
	return tools
}

func (s *Server) discoveryCacheable(discovery command.Discovery) bool {
	available := make(map[string]bool, len(s.runner.Tools()))
	for _, tool := range s.runner.Tools() {
		available[tool.Name] = tool.Available
	}
	for name, capability := range discovery.Tools {
		if available[name] && capability.Error != "" {
			return false
		}
	}
	return true
}

func (s *Server) commandSubmit(w http.ResponseWriter, r *http.Request) {
	host, err := s.db.GetHost(r.Context(), r.PathValue("id"))
	if err != nil {
		s.hostLookupError(w, r, err)
		return
	}
	if r.Form.Get("confirm") != "yes" {
		s.redirectError(w, r, "/hosts/"+host.ID+"/command", "提交命令前必须确认影响范围")
		return
	}
	tool := r.Form.Get("tool")
	args, err := commandArgsFromForm(r)
	if err != nil {
		s.redirectError(w, r, "/hosts/"+host.ID+"/command", err.Error())
		return
	}
	timeout, _ := strconv.Atoi(r.Form.Get("timeout"))
	if timeout == 0 {
		timeout = 900
	}
	sess, _ := sessionFrom(r.Context())
	label := truncateRunes(command.CommandLine(tool, args), 180)
	jobID, err := s.enqueueCommand(r, sess.User, host.ID, "command", label, tool, args, r.Form.Get("stdin"), timeout)
	if err != nil {
		s.redirectError(w, r, "/hosts/"+host.ID+"/command", err.Error())
		return
	}
	// #nosec G710 -- jobID is generated by the enqueue path and the destination is a local fixed prefix.
	http.Redirect(w, r, "/jobs/"+jobID, http.StatusSeeOther)
}

func commandArgsFromForm(r *http.Request) ([]string, error) {
	if r.Form.Get("mode") == "advanced" {
		return parseRequiredCommandArgs(r.Form.Get("raw_args"))
	}
	raw := strings.TrimSpace(r.Form.Get("args_json"))
	if raw == "" {
		return parseRequiredCommandArgs(r.Form.Get("args"))
	}
	if len(raw) > 128*1024 {
		return nil, fmt.Errorf("结构化参数过大")
	}
	var args []string
	if err := json.Unmarshal([]byte(raw), &args); err != nil {
		return nil, fmt.Errorf("结构化参数格式无效")
	}
	return args, nil
}

func parseRequiredCommandArgs(raw string) ([]string, error) {
	args, err := command.ParseArgs(raw)
	if err != nil {
		return nil, err
	}
	if len(args) == 0 {
		return nil, fmt.Errorf("命令参数不能为空")
	}
	return args, nil
}

func (s *Server) jobsPage(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFrom(r.Context())
	page := parsePage(r.URL.Query().Get("page"))
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	statusIgnored := false
	switch status {
	case "", "queued", "running", "succeeded", "failed", "cancelled":
	default:
		status = ""
		statusIgnored = true
	}
	const pageSize = 100
	jobs, err := s.db.ListJobsPage(r.Context(), sess.User.ID, sess.User.Role == "admin", status, pageSize+1, (page-1)*pageSize)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	redactJobLabels(jobs)
	hasNext := len(jobs) > pageSize
	if hasNext {
		jobs = jobs[:pageSize]
	}
	stats, err := s.db.QueueStats(r.Context())
	if err != nil {
		s.log.Warn("load job queue stats", "error", err)
	}
	groups := []failureCategory{}
	targets := []failureTarget{}
	failedStarts := []failedStart{}
	if page == 1 {
		failed, err := s.db.ListFailedJobs(r.Context(), sess.User.ID, sess.User.Role == "admin", 100)
		if err != nil {
			s.log.Warn("load failed job groups", "error", err)
		} else {
			redactJobLabels(failed)
			groups = failureGroups(failed)
			targets = repeatedFailureTargets(failed)
		}
		recent, err := s.db.ListJobsPage(r.Context(), sess.User.ID, sess.User.Role == "admin", "", 100, 0)
		if err != nil {
			s.log.Warn("load recent jobs for start status", "error", err)
		} else {
			failedStarts = latestFailedStarts(recent)
		}
	}
	due := []dueSchedule{}
	disabled := []disabledSchedule{}
	if page == 1 {
		hosts, err := s.visibleHosts(r)
		if err != nil {
			s.log.Warn("load visible hosts for schedules", "error", err)
		} else {
			items, err := s.db.ListVMSchedulesDueBefore(r.Context(), time.Now().Add(scheduleDueWithin))
			if err != nil {
				s.log.Warn("load schedules due soon", "error", err)
			} else {
				due = schedulesDueSoon(items, hosts, time.Now())
			}
			disabledItems, err := s.db.ListDisabledVMSchedules(r.Context())
			if err != nil {
				s.log.Warn("load disabled schedules", "error", err)
			} else {
				disabled = disabledSchedules(disabledItems, hosts)
			}
		}
	}
	s.render(w, r, "jobs", pageData{Title: "任务", Nav: "jobs", Data: map[string]any{
		"Jobs": jobs, "Stats": stats, "Page": page, "HasNext": hasNext, "Status": status, "StatusIgnored": statusIgnored, "FailureGroups": groups, "FailureTargets": targets, "FailedStarts": failedStarts, "LongQueued": longQueuedJobs(jobs, time.Now()), "DueSchedules": due, "DisabledSchedules": disabled,
	}})
}

func redactJobLabels(jobs []store.Job) {
	for i := range jobs {
		jobs[i].Label = command.RedactLabel(jobs[i].Tool, jobs[i].Label)
	}
}

func (s *Server) jobPage(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFrom(r.Context())
	job, err := s.db.GetJob(r.Context(), r.PathValue("id"))
	if err != nil {
		s.jobLookupError(w, r, err)
		return
	}
	if !s.canAccessJob(sess.User, job) {
		s.renderError(w, r, http.StatusForbidden, "无权访问", "该任务属于其他用户。")
		return
	}
	job.Sensitive = effectiveJobSensitive(job)
	protected := job.Sensitive && sess.User.Role != "admin"
	if protected {
		job.Label = job.Tool + " [敏感参数已隐藏]"
		job.ArgsJSON = `["敏感参数已隐藏"]`
		job.Stdin = ""
		job.Output = "敏感命令输出仅管理员可见。"
		job.Error = ""
	}
	var args []string
	if err := json.Unmarshal([]byte(job.ArgsJSON), &args); err == nil {
		if pretty, err := json.MarshalIndent(args, "", "  "); err == nil {
			job.ArgsJSON = string(pretty)
		}
	}
	commandLine := command.CommandLine(job.Tool, args)
	if protected {
		commandLine = job.Tool + " [敏感参数已隐藏]"
	}
	s.render(w, r, "job_detail", pageData{Title: job.Label, Nav: "jobs", Data: map[string]any{
		"Job": job, "CommandLine": commandLine, "Retry": jobRetry(job, sess.User.Role),
	}})
}

func (s *Server) jobCancel(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFrom(r.Context())
	job, err := s.db.GetJob(r.Context(), r.PathValue("id"))
	if err != nil {
		s.jobLookupError(w, r, err)
		return
	}
	if !s.canAccessJob(sess.User, job) {
		s.renderError(w, r, http.StatusForbidden, "无权访问", "该任务属于其他用户。")
		return
	}
	if job.Status != "queued" && job.Status != "running" {
		s.redirectError(w, r, "/jobs/"+job.ID, "任务已经结束，无法取消")
		return
	}
	active, err := s.db.RequestCancelJob(r.Context(), job.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if !active {
		s.redirectError(w, r, "/jobs/"+job.ID, "任务已经结束，无法取消")
		return
	}
	s.audit.Record(r.Context(), store.Audit{ActorID: sess.User.ID, ActorName: sess.User.Username, Action: "job.cancel", HostID: job.HostID, RemoteIP: s.clientIP(r), Detail: map[string]any{"job_id": job.ID}})
	http.Redirect(w, r, flashURL("/jobs/"+job.ID, "取消请求已提交", "ok"), http.StatusSeeOther)
}

type jobAPIResponse struct {
	ID         string `json:"id"`
	Status     string `json:"status"`
	Output     string `json:"output"`
	Error      string `json:"error"`
	Progress   string `json:"progress,omitempty"`
	Elapsed    string `json:"elapsed,omitempty"`
	Created    string `json:"created_at,omitempty"`
	Started    string `json:"started_at,omitempty"`
	Finished   string `json:"finished_at,omitempty"`
	RetryHref  string `json:"retry_href,omitempty"`
	RetryLabel string `json:"retry_label,omitempty"`
}

func (s *Server) recentJobsAPI(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFrom(r.Context())
	jobs, err := s.db.ListRecentJobs(r.Context(), sess.User.ID, sess.User.Role == "admin", recentJobLimit)
	if err != nil {
		s.log.Error("load recent jobs", "error", err)
		writeAPIError(w, r, http.StatusInternalServerError, "internal_error", "Could not load recent jobs")
		return
	}
	redactJobLabels(jobs)
	items := make([]recentJobItem, 0, len(jobs))
	active := 0
	for _, job := range jobs {
		if job.Status == "running" || job.Status == "queued" {
			active++
		}
		items = append(items, recentJobItemFrom(job))
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(recentJobsResponse{Jobs: items, Active: active, Running: countJobStatus(jobs, "running"), Queued: countJobStatus(jobs, "queued")})
}

func countJobStatus(jobs []store.Job, status string) int {
	count := 0
	for _, job := range jobs {
		if job.Status == status {
			count++
		}
	}
	return count
}

const recentJobLimit = 12

type recentJobsResponse struct {
	Jobs    []recentJobItem `json:"jobs"`
	Active  int             `json:"active"`
	Running int             `json:"running"`
	Queued  int             `json:"queued"`
}

type recentJobItem struct {
	ID         string `json:"id"`
	Label      string `json:"label"`
	Kind       string `json:"kind"`
	KindName   string `json:"kind_name"`
	Target     string `json:"target"`
	Status     string `json:"status"`
	StatusName string `json:"status_name"`
	Created    string `json:"created"`
	Elapsed    string `json:"elapsed"`
	Error      string `json:"error,omitempty"`
	Href       string `json:"href"`
}

func recentJobItemFrom(job store.Job) recentJobItem {
	return recentJobItem{
		ID: job.ID, Label: job.Label, Kind: job.Kind, KindName: jobKindName(job.Kind),
		Target: jobTargetLabel(job), Status: job.Status, StatusName: statusName(job.Status),
		Created: recentJobTime(job.CreatedAt), Elapsed: recentJobElapsed(job),
		Error: job.Error,
		Href:  "/jobs/" + url.PathEscape(job.ID),
	}
}

func recentJobTime(value time.Time) string {
	if value.IsZero() || value.Unix() <= 0 {
		return ""
	}
	return value.Local().Format("2006-01-02 15:04:05")
}

func recentJobElapsed(job store.Job) string {
	if text := jobElapsedText(job); text != "" {
		return text
	}
	if job.StartedAt.IsZero() || job.StartedAt.Unix() <= 0 || job.FinishedAt.IsZero() || job.FinishedAt.Unix() <= 0 {
		return ""
	}
	if !job.FinishedAt.After(job.StartedAt) {
		return ""
	}
	elapsed := job.FinishedAt.Sub(job.StartedAt).Round(time.Second)
	if elapsed < time.Second {
		return "不到 1 秒"
	}
	hours := int(elapsed / time.Hour)
	minutes := int((elapsed % time.Hour) / time.Minute)
	seconds := int((elapsed % time.Minute) / time.Second)
	switch {
	case hours > 0:
		return formatElapsedParts(hours, "小时", minutes, "分", seconds, "秒")
	case minutes > 0:
		return formatElapsedParts(minutes, "分", seconds, "秒", 0, "")
	default:
		return formatElapsedParts(seconds, "秒", 0, "", 0, "")
	}
}

func jobKindName(kind string) string {
	switch kind {
	case "command":
		return "命令"
	case "vm-create":
		return "创建虚拟机"
	case "vm-clone":
		return "克隆"
	case "vm-action":
		return "虚拟机操作"
	case "host-test":
		return "主机检查"
	case "host-action":
		return "主机操作"
	case "filesystem-inspect":
		return "文件系统检查"
	case "storage-action":
		return "存储"
	case "network-action":
		return "网络"
	case "disk-action":
		return "磁盘"
	case "vm-resource":
		return "资源配置"
	case "backup-policy":
		return "备份"
	case "vm-nic":
		return "网卡"
	case "vm-firewall":
		return "网卡过滤"
	case "vm-debug":
		return "调试"
	case "vm-video":
		return "显示"
	case "vm-disk-controller":
		return "磁盘控制器"
	case "vm-profile":
		return "配置档案"
	case "vm-device":
		return "设备"
	case "vm-performance":
		return "性能"
	case "vm-boot":
		return "启动项"
	default:
		if kind == "" {
			return "任务"
		}
		return kind
	}
}

func jobTargetLabel(job store.Job) string {
	if job.HostName != "" {
		return job.HostName
	}
	return jobHostLabel(job)
}

func (s *Server) jobAPI(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFrom(r.Context())
	job, err := s.db.GetJob(r.Context(), r.PathValue("id"))
	if err != nil {
		if store.IsNotFound(err) {
			if isAPIV1Path(r.URL.Path) {
				writeAPIError(w, r, http.StatusNotFound, "job_not_found", "Job not found")
			} else {
				writeJSONError(w, http.StatusNotFound, "job not found")
			}
		} else {
			s.log.Error("load job API", "job_id", r.PathValue("id"), "error", err)
			if isAPIV1Path(r.URL.Path) {
				writeAPIError(w, r, http.StatusInternalServerError, "internal_error", "Could not load the job")
			} else {
				writeJSONError(w, http.StatusInternalServerError, "internal server error")
			}
		}
		return
	}
	if !s.canAccessJob(sess.User, job) {
		if isAPIV1Path(r.URL.Path) {
			writeAPIError(w, r, http.StatusForbidden, "forbidden", "The current API identity cannot access this job")
		} else {
			writeJSONError(w, http.StatusForbidden, "forbidden")
		}
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	resp := jobAPIResponse{ID: job.ID, Status: job.Status, Output: job.Output, Error: job.Error}
	if job.Status == "running" {
		resp.Progress = job.Progress
		resp.Elapsed = jobElapsedText(job)
	}
	if !job.CreatedAt.IsZero() && job.CreatedAt.Unix() > 0 {
		resp.Created = job.CreatedAt.Format(time.RFC3339)
	}
	if !job.StartedAt.IsZero() && job.StartedAt.Unix() > 0 {
		resp.Started = job.StartedAt.Format(time.RFC3339)
	}
	job.Sensitive = effectiveJobSensitive(job)
	if job.Sensitive && sess.User.Role != "admin" {
		resp.Output = "敏感命令输出仅管理员可见。"
		resp.Error = ""
	}
	if !job.FinishedAt.IsZero() && job.FinishedAt.Unix() > 0 {
		resp.Finished = job.FinishedAt.Format(time.RFC3339)
	}
	if job.Status == "failed" && !(job.Sensitive && sess.User.Role != "admin") {
		retry := jobRetry(job, sess.User.Role)
		if safeJobRetryHref(retry.Href) {
			resp.RetryHref = retry.Href
			resp.RetryLabel = retry.Label
		}
	}
	_ = json.NewEncoder(w).Encode(resp)
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func (s *Server) canAccessJob(user store.User, job store.Job) bool {
	return user.Role == "admin" || job.UserID == user.ID
}

func effectiveJobSensitive(job store.Job) bool {
	if job.Sensitive {
		return true
	}
	if job.Kind != "command" {
		return false
	}
	var args []string
	if json.Unmarshal([]byte(job.ArgsJSON), &args) != nil {
		return true
	}
	sensitive, _ := command.Sensitive(job.Tool, args)
	return sensitive
}

func jobHostLabel(job store.Job) string {
	if job.HostName != "" {
		return job.HostName
	}
	if job.HostID != "" {
		return "主机已删除或不可用"
	}
	return "未绑定主机（不会执行）"
}

func (s *Server) jobLookupError(w http.ResponseWriter, r *http.Request, err error) {
	if store.IsNotFound(err) {
		s.renderError(w, r, http.StatusNotFound, "任务不存在", "该任务不存在或已被清理。")
		return
	}
	s.serverError(w, r, err)
}

func (s *Server) consolePage(w http.ResponseWriter, r *http.Request) {
	host, err := s.db.GetHost(r.Context(), r.PathValue("host"))
	if err != nil {
		s.hostLookupError(w, r, err)
		return
	}
	vmName := r.PathValue("vm")
	if err := libvirt.ValidateName(vmName); err != nil {
		s.renderError(w, r, http.StatusBadRequest, "名称无效", err.Error())
		return
	}
	info, err := s.libvirt.DomainInfo(r.Context(), host.ID, vmName)
	if err != nil {
		if errors.Is(err, libvirt.ErrDomainNotFound) {
			s.renderError(w, r, http.StatusNotFound, "虚拟机不存在", "这台主机上没有名为“"+vmName+"”的虚拟机。请回到虚拟机列表核对名称后再打开控制台。")
			return
		}
		s.logRequestError(r, "read console VM state", err)
		s.renderError(w, r, http.StatusBadGateway, "无法打开控制台", "无法读取虚拟机状态，请检查主机连接或查看服务日志。")
		return
	}
	state := info["State"]
	if allowed, accessErr := s.canUseConsole(r, host.ID, vmName); accessErr != nil || !allowed {
		s.renderError(w, r, http.StatusForbidden, "无权打开控制台", "当前账号没有该虚拟机的桌面授权。")
		return
	}
	if !consoleAvailable(state) {
		s.renderError(w, r, http.StatusConflict, "虚拟机未运行", "当前虚拟机状态为“"+consoleStateName(state)+"”，请先启动虚拟机再打开控制台。")
		return
	}
	con, err := s.libvirt.Console(r.Context(), host.ID, vmName)
	if err != nil {
		if con.Type == "spice" {
			http.Redirect(w, r, "/console/"+url.PathEscape(host.ID)+"/"+url.PathEscape(vmName)+"/spice", http.StatusSeeOther)
			return
		}
		s.logRequestError(r, "read console configuration", err)
		s.renderError(w, r, http.StatusBadGateway, "无法打开控制台", "无法读取虚拟机控制台配置，请检查主机连接或查看服务日志。")
		return
	}
	sess, _ := sessionFrom(r.Context())
	wsToken, err := s.tokens.Issue(host.ID, vmName, sess.User.ID, consolepkg.ScopeWebSocket, time.Now())
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	passwordToken, err := s.tokens.Issue(host.ID, vmName, sess.User.ID, consolepkg.ScopePassword, time.Now())
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	wsPath := "/console/" + url.PathEscape(host.ID) + "/" + url.PathEscape(vmName) + "/ws?token=" + url.QueryEscape(wsToken)
	passwordURL := "/console/" + url.PathEscape(host.ID) + "/" + url.PathEscape(vmName) + "/password?token=" + url.QueryEscape(passwordToken)
	s.render(w, r, "console", pageData{Title: "控制台 · " + vmName, Nav: "vms", Data: map[string]any{
		"HostID": host.ID, "HostName": host.Name, "VM": vmName, "WSURL": wsPath, "PasswordURL": passwordURL,
		"AllowInsecureConsole": s.cfg.AllowInsecureConsole, "ConsoleWarnings": consoleSecurityWarnings(con),
	}})
}

func (s *Server) spiceViewerRejected(w http.ResponseWriter, r *http.Request) {
	s.renderError(w, r, http.StatusForbidden, "不能提交连接文件", "SPICE 连接文件只能下载，不能通过 POST 提交或改写。")
}

func (s *Server) spiceViewerFile(w http.ResponseWriter, r *http.Request) {
	host, err := s.db.GetHost(r.Context(), r.PathValue("host"))
	if err != nil {
		s.hostLookupError(w, r, err)
		return
	}
	vmName := r.PathValue("vm")
	if err := libvirt.ValidateName(vmName); err != nil {
		s.renderError(w, r, http.StatusBadRequest, "名称无效", err.Error())
		return
	}
	if !host.Enabled {
		s.renderError(w, r, http.StatusBadGateway, "无法下载连接文件", "主机当前不可用。")
		return
	}
	info, err := s.libvirt.DomainInfo(r.Context(), host.ID, vmName)
	if err != nil {
		s.logRequestError(r, "read spice viewer VM state", err)
		s.renderError(w, r, http.StatusBadGateway, "无法下载连接文件", "无法读取虚拟机状态，请检查主机连接或查看服务日志。")
		return
	}
	if allowed, accessErr := s.canUseConsole(r, host.ID, vmName); accessErr != nil || !allowed {
		s.renderError(w, r, http.StatusForbidden, "无权下载连接文件", "当前账号没有该虚拟机的桌面授权。")
		return
	}
	if !consoleAvailable(info["State"]) {
		s.renderError(w, r, http.StatusConflict, "虚拟机未运行", "当前虚拟机状态为“"+consoleStateName(info["State"])+"”，请先启动虚拟机再下载 SPICE 连接文件。")
		return
	}
	con, err := s.libvirt.SPICE(r.Context(), host.ID, vmName)
	if err != nil {
		s.logRequestError(r, "read spice viewer configuration", consolepkg.RedactError(err))
		s.renderError(w, r, http.StatusConflict, "没有可用的 SPICE 控制台", "这台虚拟机没有已分配端口的 SPICE 图形设备。")
		return
	}
	uri, err := libvirt.DecryptURI(s.cipher, host)
	if err != nil {
		s.logRequestError(r, "decrypt spice viewer host", err)
		s.renderError(w, r, http.StatusBadGateway, "无法下载连接文件", "无法读取主机连接地址。")
		return
	}
	body, err := consolepkg.SPICEViewerFile(vmName, uri, con)
	if err != nil {
		s.logRequestError(r, "build spice viewer file", err)
		s.renderError(w, r, http.StatusConflict, "无法生成连接文件", err.Error())
		return
	}
	if sess, ok := sessionFrom(r.Context()); ok {
		s.audit.Record(r.Context(), store.Audit{ActorID: sess.User.ID, ActorName: sess.User.Username,
			Action: "console.spice_viewer", HostID: host.ID, VMName: vmName, RemoteIP: s.clientIP(r)})
	}
	w.Header().Set("Content-Type", "application/x-virt-viewer")
	w.Header().Set("Content-Disposition", "attachment; filename="+consolepkg.ViewerFilename(vmName))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write([]byte(body))
}

func (s *Server) consoleWS(w http.ResponseWriter, r *http.Request) {
	claims, host, token, ok := s.validateConsoleRequest(w, r, consolepkg.ScopeWebSocket)
	if !ok {
		return
	}
	if !s.acquireConsoleSlot() {
		w.Header().Set("Retry-After", "1")
		http.Error(w, "console capacity exhausted", http.StatusServiceUnavailable)
		return
	}
	defer s.releaseConsoleSlot()
	uri, err := libvirt.DecryptURI(s.cipher, host)
	if err != nil {
		s.logRequestError(r, "decrypt console host credentials", err)
		http.Error(w, "host credentials unavailable", http.StatusInternalServerError)
		return
	}
	con, err := s.libvirt.Console(r.Context(), host.ID, claims.VM)
	if err != nil {
		s.logRequestError(r, "read console websocket configuration", err)
		http.Error(w, "console backend unavailable", http.StatusBadGateway)
		return
	}
	backend, err := consolepkg.Dial(r.Context(), uri, con, consolepkg.DialOptions{
		SSHPath:          s.cfg.SSHBin,
		AllowInsecureVNC: s.cfg.AllowInsecureVNC,
		LoopbackAddress:  s.cfg.ConsoleLoopbackAddress,
	})
	if err != nil {
		s.logRequestError(r, "dial console backend", err)
		http.Error(w, "console backend unavailable", http.StatusBadGateway)
		return
	}
	defer s.trackConsoleBackend(backend)()
	// Consume the bearer token only after the backend is reachable. Capacity
	// exhaustion, a stopped VM or a broken SSH tunnel no longer burns the token
	// and force the operator to reload the page.
	if !s.claimConsoleToken(w, r, token, claims) {
		_ = backend.Close()
		return
	}
	s.consoleSessions.Add(1)
	defer s.consoleSessions.Add(-1)
	sess, _ := sessionFrom(r.Context())
	s.audit.Record(r.Context(), store.Audit{ActorID: sess.User.ID, ActorName: sess.User.Username,
		Action: "console.open", HostID: host.ID, VMName: claims.VM, RemoteIP: s.clientIP(r)})
	defer s.audit.Record(context.Background(), store.Audit{ActorID: sess.User.ID, ActorName: sess.User.Username,
		Action: "console.close", HostID: host.ID, VMName: claims.VM, RemoteIP: s.clientIP(r)})
	if err := s.proxy.Upgrade(w, r, backend); err != nil {
		s.log.Warn("console proxy closed", "error", err, "host", host.Name, "vm", claims.VM)
	}
}

func (s *Server) spiceProxyPage(w http.ResponseWriter, r *http.Request) {
	host, err := s.db.GetHost(r.Context(), r.PathValue("host"))
	if err != nil {
		s.hostLookupError(w, r, err)
		return
	}
	vmName := r.PathValue("vm")
	if err := libvirt.ValidateName(vmName); err != nil {
		s.renderError(w, r, http.StatusBadRequest, "名称无效", err.Error())
		return
	}
	if !host.Enabled {
		s.renderError(w, r, http.StatusBadGateway, "无法打开 SPICE 代理", "主机当前不可用。")
		return
	}
	info, err := s.libvirt.DomainInfo(r.Context(), host.ID, vmName)
	if err != nil {
		if errors.Is(err, libvirt.ErrDomainNotFound) {
			s.renderError(w, r, http.StatusNotFound, "虚拟机不存在", "这台主机上没有名为“"+vmName+"”的虚拟机。")
			return
		}
		s.logRequestError(r, "read spice proxy VM state", err)
		s.renderError(w, r, http.StatusBadGateway, "无法打开 SPICE 代理", "无法读取虚拟机状态，请检查主机连接或查看服务日志。")
		return
	}
	if allowed, accessErr := s.canUseConsole(r, host.ID, vmName); accessErr != nil || !allowed {
		s.renderError(w, r, http.StatusForbidden, "无权打开 SPICE 代理", "当前账号没有该虚拟机的桌面授权。")
		return
	}
	if !consoleAvailable(info["State"]) {
		s.renderError(w, r, http.StatusConflict, "虚拟机未运行", "当前虚拟机状态为“"+consoleStateName(info["State"])+"”，请先启动虚拟机再打开 SPICE 代理。")
		return
	}
	con, err := s.libvirt.SPICE(r.Context(), host.ID, vmName)
	if err != nil {
		s.logRequestError(r, "read spice proxy configuration", consolepkg.RedactError(err))
		s.renderError(w, r, http.StatusConflict, "没有可用的 SPICE 控制台", "这台虚拟机没有已分配端口的 SPICE 图形设备。")
		return
	}
	sess, _ := sessionFrom(r.Context())
	wsToken, err := s.tokens.Issue(host.ID, vmName, sess.User.ID, consolepkg.ScopeSPICE, time.Now())
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	wsPath := "/console/" + url.PathEscape(host.ID) + "/" + url.PathEscape(vmName) + "/spice/ws?token=" + url.QueryEscape(wsToken)
	viewerPath := "/console/" + url.PathEscape(host.ID) + "/" + url.PathEscape(vmName) + "/spice.vv"
	s.render(w, r, "spice", pageData{Title: "SPICE 代理 · " + vmName, Nav: "vms", Data: map[string]any{
		"HostID": host.ID, "HostName": host.Name, "VM": vmName, "WSURL": wsPath, "ViewerURL": viewerPath,
		"TLSOnly": con.TLSPort > 0 && con.Port <= 0, "HasPassword": strings.TrimSpace(con.Password) != "",
		"AllowInsecureConsole": s.cfg.AllowInsecureConsole, "ConsoleWarnings": consoleSecurityWarnings(con),
	}})
}

func (s *Server) spiceProxyWS(w http.ResponseWriter, r *http.Request) {
	claims, host, token, ok := s.validateConsoleRequest(w, r, consolepkg.ScopeSPICE)
	if !ok {
		return
	}
	if !s.acquireConsoleSlot() {
		w.Header().Set("Retry-After", "1")
		http.Error(w, "console capacity exhausted", http.StatusServiceUnavailable)
		return
	}
	defer s.releaseConsoleSlot()
	uri, err := libvirt.DecryptURI(s.cipher, host)
	if err != nil {
		s.logRequestError(r, "decrypt spice proxy host credentials", err)
		http.Error(w, "host credentials unavailable", http.StatusInternalServerError)
		return
	}
	con, err := s.libvirt.SPICE(r.Context(), host.ID, claims.VM)
	if err != nil {
		s.logRequestError(r, "read spice proxy websocket configuration", consolepkg.RedactError(err))
		http.Error(w, "spice backend unavailable", http.StatusBadGateway)
		return
	}
	if con.TLSPort > 0 && con.Port <= 0 {
		http.Error(w, "spice tls is not proxied", http.StatusConflict)
		return
	}
	backend, err := consolepkg.Dial(r.Context(), uri, con, consolepkg.DialOptions{
		SSHPath:          s.cfg.SSHBin,
		AllowInsecureVNC: s.cfg.AllowInsecureVNC,
		LoopbackAddress:  s.cfg.ConsoleLoopbackAddress,
	})
	if err != nil {
		s.logRequestError(r, "dial spice proxy backend", err)
		http.Error(w, "spice backend unavailable", http.StatusBadGateway)
		return
	}
	defer s.trackConsoleBackend(backend)()
	if !s.claimConsoleToken(w, r, token, claims) {
		_ = backend.Close()
		return
	}
	s.consoleSessions.Add(1)
	defer s.consoleSessions.Add(-1)
	sess, _ := sessionFrom(r.Context())
	s.audit.Record(r.Context(), store.Audit{ActorID: sess.User.ID, ActorName: sess.User.Username,
		Action: "console.spice_open", HostID: host.ID, VMName: claims.VM, RemoteIP: s.clientIP(r)})
	defer s.audit.Record(context.Background(), store.Audit{ActorID: sess.User.ID, ActorName: sess.User.Username,
		Action: "console.spice_close", HostID: host.ID, VMName: claims.VM, RemoteIP: s.clientIP(r)})
	if err := s.proxy.Upgrade(w, r, backend); err != nil {
		s.log.Warn("spice proxy closed", "error", err, "host", host.Name, "vm", claims.VM)
	}
}

func (s *Server) acquireConsoleSlot() bool {
	if s.consoleSlots == nil {
		return true
	}
	select {
	case s.consoleSlots <- struct{}{}:
		return true
	default:
		return false
	}
}

func (s *Server) releaseConsoleSlot() {
	if s.consoleSlots != nil {
		<-s.consoleSlots
	}
}

func (s *Server) consolePassword(w http.ResponseWriter, r *http.Request) {
	claims, host, token, ok := s.validateConsoleRequest(w, r, consolepkg.ScopePassword)
	if !ok {
		return
	}
	con, err := s.libvirt.Console(r.Context(), host.ID, r.PathValue("vm"))
	if err != nil {
		s.logRequestError(r, "read console password", err)
		writeJSONError(w, http.StatusBadGateway, "console unavailable")
		return
	}
	if !s.claimConsoleToken(w, r, token, claims) {
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if sess, ok := sessionFrom(r.Context()); ok {
		s.audit.Record(r.Context(), store.Audit{ActorID: sess.User.ID, ActorName: sess.User.Username,
			Action: "console.password_view", HostID: host.ID, VMName: claims.VM, RemoteIP: s.clientIP(r)})
	}
	_ = json.NewEncoder(w).Encode(map[string]string{"password": con.Password})
}

func (s *Server) validateConsoleRequest(w http.ResponseWriter, r *http.Request, scope consolepkg.Scope) (consolepkg.Claims, store.Host, string, bool) {
	sess, ok := sessionFrom(r.Context())
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "authentication required")
		return consolepkg.Claims{}, store.Host{}, "", false
	}
	token := r.URL.Query().Get("token")
	claims, err := s.tokens.Validate(token, scope, consolepkg.Binding{
		HostID: r.PathValue("host"), VM: r.PathValue("vm"), UserID: sess.User.ID,
	}, time.Now())
	if err != nil {
		if errors.Is(err, consolepkg.ErrBindingMismatch) {
			writeJSONError(w, http.StatusForbidden, "console token does not match request")
			return consolepkg.Claims{}, store.Host{}, "", false
		}
		writeJSONError(w, http.StatusUnauthorized, err.Error())
		return consolepkg.Claims{}, store.Host{}, "", false
	}
	if err := libvirt.ValidateName(claims.VM); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid VM name")
		return consolepkg.Claims{}, store.Host{}, "", false
	}
	host, err := s.db.GetHost(r.Context(), claims.HostID)
	if err != nil {
		s.logRequestError(r, "load console host", err)
		writeJSONError(w, http.StatusBadGateway, "host unavailable")
		return consolepkg.Claims{}, store.Host{}, "", false
	}
	if !host.Enabled {
		writeJSONError(w, http.StatusBadGateway, "host unavailable")
		return consolepkg.Claims{}, store.Host{}, "", false
	}
	allowed, err := s.canUseConsole(r, host.ID, claims.VM)
	if err != nil || !allowed {
		writeJSONError(w, http.StatusForbidden, "console access denied")
		return consolepkg.Claims{}, store.Host{}, "", false
	}
	return claims, host, token, true
}

func (s *Server) claimConsoleToken(w http.ResponseWriter, r *http.Request, token string, claims consolepkg.Claims) bool {
	claimed, err := s.db.ClaimConsoleToken(r.Context(), auth.TokenHash(token), time.Unix(claims.Expiry, 0))
	if err != nil {
		s.serverError(w, r, err)
		return false
	}
	if !claimed {
		writeJSONError(w, http.StatusUnauthorized, "console token already used")
		return false
	}
	return true
}

func networkKnown(r *http.Request, s *Server, hostID, networkName string) bool {
	// A VM detail page already holds most of the shared libvirt read slots.
	// Reusing that request deadline makes a defined but inactive network look
	// missing. The name check only needs the network list, on its own clock.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 8*time.Second)
	defer cancel()
	networks, err := s.libvirt.ListNetworkNames(ctx, hostID)
	if err != nil {
		return false
	}
	for _, network := range networks {
		if network == networkName {
			return true
		}
	}
	return false
}
