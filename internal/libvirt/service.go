package libvirt

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"webvirtcloud-go/internal/command"
	"webvirtcloud-go/internal/secret"
	"webvirtcloud-go/internal/store"
)

const maxConcurrentLibvirtReads = 16
const maxScreenshotBytes = 8 << 20

// ErrPoolActive means pool-undefine was refused because the pool is still
// running. virsh only undefines an inactive pool; stopping it is separate.
var ErrPoolActive = errors.New("storage pool is still active")

type Service struct {
	store  *store.Store
	cipher *secret.Cipher
	runner *command.Runner
	slots  chan struct{}
}

func New(db *store.Store, cipher *secret.Cipher, runner *command.Runner) *Service {
	return &Service{
		store: db, cipher: cipher, runner: runner,
		slots: make(chan struct{}, maxConcurrentLibvirtReads),
	}
}

// DecryptURI centralizes the host-bound ciphertext purpose so callers do not
// accidentally accept a URI encrypted for another host.
func DecryptURI(cipher *secret.Cipher, host store.Host) (string, error) {
	if cipher == nil {
		return "", fmt.Errorf("服务端加密密钥未配置")
	}
	uri, err := cipher.OpenFor("host:"+host.ID, host.URICiphertext)
	if err != nil {
		return "", err
	}
	uri = strings.TrimSpace(uri)
	if uri == "" {
		return "", fmt.Errorf("主机 %s 没有配置 libvirt 连接 URI", host.Name)
	}
	if err := command.ValidateURI(uri); err != nil {
		return "", fmt.Errorf("主机 %s 的 libvirt 连接 URI 无效: %w", host.Name, err)
	}
	return uri, nil
}

func (s *Service) run(ctx context.Context, hostID string, args []string, timeout time.Duration) (command.Result, error) {
	if err := ctx.Err(); err != nil {
		return command.Result{}, err
	}
	if deadline, ok := ctx.Deadline(); ok {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return command.Result{}, context.DeadlineExceeded
		}
		if timeout <= 0 || remaining < timeout {
			timeout = remaining
		}
	}
	return s.runWithAccess(ctx, hostID, args, timeout, true)
}

// runBounded keeps a caller's deadline. The per-command timeout is only a
// ceiling: an overview that already gave up must not start another virsh read
// with a fresh, longer timeout.
func (s *Service) runBounded(ctx context.Context, hostID string, args []string, timeout time.Duration) (command.Result, error) {
	return s.run(ctx, hostID, args, timeout)
}

func (s *Service) runWithAccess(ctx context.Context, hostID string, args []string, timeout time.Duration, readOnly bool) (command.Result, error) {
	// ListDomains and ListPools may issue several virsh calls per request.
	// Cap them process-wide so many concurrent viewers cannot multiply into an
	// unbounded number of remote libvirt connections and child processes.
	if s.slots != nil {
		select {
		case s.slots <- struct{}{}:
			defer func() { <-s.slots }()
		case <-ctx.Done():
			return command.Result{}, ctx.Err()
		}
	}
	host, err := s.store.GetHost(ctx, hostID)
	if err != nil {
		return command.Result{}, err
	}
	request, err := hostToolRequest(s.cipher, host, "virsh", args, readOnly, timeout)
	if err != nil {
		return command.Result{}, err
	}
	return s.runner.Run(ctx, request)
}

// hostToolRequest binds a tool invocation to the execution target encoded in a
// host profile. In particular, qemu+ssh hosts must run virsh on the target
// machine instead of passing qemu+ssh://... to virsh on the panel host.
func hostToolRequest(cipher *secret.Cipher, host store.Host, tool string, args []string, readOnly bool, timeout time.Duration) (command.Request, error) {
	if !host.Enabled {
		return command.Request{}, fmt.Errorf("%w: %s", ErrHostDisabled, host.Name)
	}
	uri, err := DecryptURI(cipher, host)
	if err != nil {
		return command.Request{}, err
	}
	target, err := command.ResolveTarget(uri)
	if err != nil {
		return command.Request{}, fmt.Errorf("解析主机执行目标失败: %w", err)
	}
	if err := target.Supports(tool); err != nil {
		return command.Request{}, err
	}
	request := target.Request(tool, args, "", readOnly, timeout)
	request.HostID = host.ID
	return request, nil
}

func (s *Service) Version(ctx context.Context, hostID string) (string, error) {
	res, err := s.run(ctx, hostID, []string{"version"}, 8*time.Second)
	if err != nil {
		return res.Output(), err
	}
	return res.Output(), nil
}

func (s *Service) NodeInfo(ctx context.Context, hostID string) (string, error) {
	res, err := s.run(ctx, hostID, []string{"nodeinfo"}, 8*time.Second)
	return res.Output(), err
}

func (s *Service) Capabilities(ctx context.Context, hostID string) (string, error) {
	res, err := s.run(ctx, hostID, []string{"capabilities"}, 15*time.Second)
	return res.Output(), err
}

func (s *Service) ListDomains(ctx context.Context, hostID string) ([]Domain, error) {
	res, err := s.runBounded(ctx, hostID, []string{"list", "--all", "--name"}, 15*time.Second)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", err, strings.TrimSpace(res.Output()))
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	names := nonEmptyLines(res.Stdout)
	validNames := make([]string, 0, len(names))
	for _, name := range names {
		if ValidateName(name) == nil {
			validNames = append(validNames, name)
		}
	}
	domains := make([]Domain, len(validNames))
	for i := range domains {
		domains[i].Name = validNames[i]
	}
	forEachIndex(ctx, len(validNames), 8, func(i int) {
		name := validNames[i]
		info, infoErr := s.DomainInfo(ctx, hostID, name)
		if infoErr == nil {
			domains[i] = domainFromInfo(name, info)
		}
	})
	return domains, nil
}

func domainFromInfo(name string, info map[string]string) Domain {
	domain := Domain{Name: name, ID: info["Id"], State: info["State"], Autostart: info["Autostart"]}
	domain.VCPUs, _ = strconv.Atoi(info["CPU(s)"])
	domain.MaxMemoryKiB = parseKiBValue(info["Max memory"])
	domain.UsedMemoryKiB = parseKiBValue(info["Used memory"])
	return domain
}

var (
	ErrDomainNotFound = errors.New("virtual machine not found")
	ErrHostDisabled   = errors.New("host disabled")
)

func (s *Service) DomainInfo(ctx context.Context, hostID, name string) (map[string]string, error) {
	if err := ValidateName(name); err != nil {
		return nil, err
	}
	res, err := s.runBounded(ctx, hostID, []string{"dominfo", name}, 10*time.Second)
	if err != nil {
		output := strings.TrimSpace(res.Output())
		if domainMissing(output) {
			return nil, fmt.Errorf("%w: %s", ErrDomainNotFound, output)
		}
		return nil, fmt.Errorf("%w: %s", err, output)
	}
	return CanonicalDomainInfo(ParseKeyValue(res.Stdout)), nil
}

// CanonicalDomainInfo maps a localized virsh dominfo report onto the English
// field names callers already read. zh_CN prints 状态：运行 and 使用的内存,
// so a lookup of State or Used memory otherwise leaves a running guest blank
// and blocks its console. English keys pass through. Unknown keys stay so a
// newer field is not dropped.
func CanonicalDomainInfo(info map[string]string) map[string]string {
	labels := map[string]string{
		"名称": "Name", "状态": "State", "OS 类型": "OS Type",
		"CPU": "CPU(s)", "CPU 时间": "CPU time",
		"最大内存": "Max memory", "使用的内存": "Used memory",
		"持久": "Persistent", "自动启动": "Autostart",
		"管理的保存": "Managed save", "安全性模式": "Security model",
		"安全性 DOI": "Security DOI", "消息": "Messages",
	}
	states := map[string]string{
		"运行": "running", "关闭": "shut off", "已暂停": "paused",
		"闲置": "idle", "崩溃": "crashed", "挂起": "pmsuspended",
	}
	flags := map[string]string{
		"是": "yes", "否": "no", "启用": "enable", "禁用": "disable",
	}
	out := make(map[string]string, len(info))
	for key, value := range info {
		if canonical, ok := labels[key]; ok {
			key = canonical
		}
		switch key {
		case "State":
			if canonical, ok := states[value]; ok {
				value = canonical
			}
		case "Persistent", "Autostart", "Managed save":
			if canonical, ok := flags[value]; ok {
				value = canonical
			}
		}
		out[key] = value
	}
	return out
}

func domainMissing(output string) bool {
	text := strings.ToLower(output)
	return strings.Contains(text, "failed to get domain") || strings.Contains(output, "无法获得域")
}

func (s *Service) DomainXML(ctx context.Context, hostID, name string) (string, error) {
	return s.domainXML(ctx, hostID, name, false)
}

// DomainXMLSecure requests libvirt security-sensitive XML fields such as VNC
// passwords. Callers must keep the result server-side unless the requesting
// user is explicitly authorized to view those secrets.
func (s *Service) DomainXMLSecure(ctx context.Context, hostID, name string) (string, error) {
	return s.domainXML(ctx, hostID, name, true)
}

func (s *Service) domainXML(ctx context.Context, hostID, name string, includeSecurity bool) (string, error) {
	if err := ValidateName(name); err != nil {
		return "", err
	}
	args := []string{"dumpxml"}
	if includeSecurity {
		args = append(args, "--security-info")
	}
	args = append(args, name)
	// A read-only libvirt connection may not request secure XML, even when
	// polkit allows the service account to read domain secrets.
	res, err := s.runWithAccess(ctx, hostID, args, 10*time.Second, !includeSecurity)
	if err != nil {
		return "", fmt.Errorf("%w: %s", err, strings.TrimSpace(res.Output()))
	}
	return res.Stdout, nil
}

func (s *Service) BlockDevices(ctx context.Context, hostID, name string) (string, error) {
	if err := ValidateName(name); err != nil {
		return "", err
	}
	res, err := s.run(ctx, hostID, []string{"domblklist", name, "--details"}, 10*time.Second)
	return res.Output(), err
}

func (s *Service) Interfaces(ctx context.Context, hostID, name string) (string, error) {
	if err := ValidateName(name); err != nil {
		return "", err
	}
	res, err := s.run(ctx, hostID, []string{"domiflist", name}, 10*time.Second)
	return res.Output(), err
}

func (s *Service) GuestAddresses(ctx context.Context, hostID, name string) ([]GuestAddress, error) {
	if err := ValidateName(name); err != nil {
		return nil, err
	}
	agentRes, agentErr := s.run(ctx, hostID, []string{"domifaddr", name, "--source", "agent"}, 10*time.Second)
	agentAddresses := ParseGuestAddresses(agentRes.Stdout, "guest agent")
	if agentErr == nil && len(agentAddresses) > 0 {
		return agentAddresses, nil
	}
	leaseRes, leaseErr := s.run(ctx, hostID, []string{"domifaddr", name, "--source", "lease"}, 10*time.Second)
	leaseAddresses := ParseGuestAddresses(leaseRes.Stdout, "DHCP 租约")
	if leaseErr == nil && len(leaseAddresses) > 0 {
		return leaseAddresses, nil
	}
	if agentErr != nil && leaseErr != nil {
		return nil, fmt.Errorf("%w: %s", agentErr, strings.TrimSpace(agentRes.Output()+" "+leaseRes.Output()))
	}
	return nil, nil
}

func (s *Service) BlockErrors(ctx context.Context, hostID, name string) (string, error) {
	if err := ValidateName(name); err != nil {
		return "", err
	}
	res, err := s.run(ctx, hostID, []string{"domblkerror", name}, 10*time.Second)
	if err != nil {
		return res.Output(), fmt.Errorf("%w: %s", err, strings.TrimSpace(res.Output()))
	}
	return blockErrorReport(res.Stdout), nil
}

// blockErrorReport keeps a real domblkerror fault and drops the localized
// "none" line. zh_CN prints 未找到错误, which is not empty after trimming, so
// the detail page otherwise shows a clean disk as a block error. English
// "No errors found" is the same report.
func blockErrorReport(output string) string {
	if blockErrorsClear(output) {
		return ""
	}
	return output
}

func blockErrorsClear(output string) bool {
	lines := nonEmptyLines(output)
	if len(lines) != 1 {
		return false
	}
	switch strings.ToLower(lines[0]) {
	case "no errors found", "未找到错误":
		return true
	default:
		return false
	}
}

func (s *Service) MemoryStats(ctx context.Context, hostID, name string) (string, error) {
	if err := ValidateName(name); err != nil {
		return "", err
	}
	res, err := s.run(ctx, hostID, []string{"dommemstat", name}, 10*time.Second)
	if err != nil {
		return res.Output(), fmt.Errorf("%w: %s", err, strings.TrimSpace(res.Output()))
	}
	return formatMemoryStats(res.Stdout)
}

func (s *Service) GuestOSInfo(ctx context.Context, hostID, name string) (string, error) {
	if err := ValidateName(name); err != nil {
		return "", err
	}
	res, err := s.run(ctx, hostID, []string{"guestinfo", name, "--os"}, 10*time.Second)
	return strings.TrimSpace(res.Stdout), err
}

func (s *Service) GuestFilesystems(ctx context.Context, hostID, name string) (string, error) {
	if err := ValidateName(name); err != nil {
		return "", err
	}
	res, err := s.run(ctx, hostID, []string{"domfsinfo", name}, 10*time.Second)
	return strings.TrimSpace(res.Stdout), err
}

func (s *Service) GuestHostname(ctx context.Context, hostID, name string) (string, error) {
	if err := ValidateName(name); err != nil {
		return "", err
	}
	res, err := s.run(ctx, hostID, []string{"domhostname", name, "--source", "agent"}, 10*time.Second)
	if err != nil {
		return "", fmt.Errorf("%w: %s", err, strings.TrimSpace(res.Output()))
	}
	return strings.TrimSpace(res.Stdout), nil
}

func (s *Service) GuestAgentInfo(ctx context.Context, hostID, name string) (string, error) {
	if err := ValidateName(name); err != nil {
		return "", err
	}
	// Unfiltered guestinfo also prints logged-in usernames. The detail page
	// only needs the probes that do not name those accounts.
	res, err := s.runWithAccess(ctx, hostID, []string{"guestinfo", name, "--os", "--timezone", "--hostname", "--load"}, 10*time.Second, false)
	if err != nil {
		return "", guestAgentError(err, res.Output())
	}
	return redactGuestAgentText(res.Output()), nil
}

// guestAgentError keeps a failed guest-agent probe off the detail page.
// virsh repeats the libvirt message, and that message can include a guest
// path or account. Callers still see whether the agent is offline.
func guestAgentError(err error, output string) error {
	if err == nil {
		return nil
	}
	if guestAgentUnavailable(err) || guestAgentUnavailable(errors.New(output)) {
		return fmt.Errorf("客户机代理未连接")
	}
	return fmt.Errorf("客户机代理没有返回信息")
}

// redactGuestAgentText drops guest account names if a future probe still
// returns them. OS, timezone, hostname, and load lines stay visible.
func redactGuestAgentText(output string) string {
	var kept []string
	for _, line := range strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		key, _, _ := strings.Cut(trimmed, ":")
		key = strings.ToLower(strings.TrimSpace(key))
		if strings.HasPrefix(key, "user.") {
			continue
		}
		kept = append(kept, line)
	}
	return strings.Join(kept, "\n")
}

func (s *Service) RecentEvents(ctx context.Context, hostID, name string) (string, error) {
	if err := ValidateName(name); err != nil {
		return "", err
	}
	res, err := s.runWithAccess(ctx, hostID, []string{"event", name, "--all", "--timestamp", "--timeout", "1"}, 5*time.Second, false)
	output := res.Output()
	if err != nil && strings.Contains(strings.ToLower(output), "events received: 0") {
		return output, nil
	}
	return output, err
}

func (s *Service) ListBackups(ctx context.Context, hostID, name string) ([]Backup, error) {
	if err := ValidateName(name); err != nil {
		return nil, err
	}
	res, err := s.run(ctx, hostID, []string{"checkpoint-list", name, "--parent"}, 10*time.Second)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", err, strings.TrimSpace(res.Output()))
	}
	rows := ParseTable(res.Stdout)
	out := make([]Backup, 0, len(rows))
	for _, row := range rows {
		if len(row) == 0 || ValidateName(row[0]) != nil {
			continue
		}
		item := Backup{Name: row[0], State: "checkpoint"}
		// virsh checkpoint-list --parent prints Name, Creation Time, Parent.
		// The creation time is not a checkpoint name; treating it as the parent
		// marks every real chain incomplete and hides the age of the backup.
		if len(row) > 1 {
			item.CreatedAt = row[1]
		}
		if len(row) > 2 && row[2] != "-" && ValidateName(row[2]) == nil {
			item.Parent = row[2]
		}
		out = append(out, item)
	}
	return out, nil
}

func (s *Service) ListSnapshots(ctx context.Context, hostID, name string) ([]Snapshot, error) {
	return s.listSnapshots(ctx, hostID, name, true)
}

func (s *Service) ListSnapshotNames(ctx context.Context, hostID, name string) ([]Snapshot, error) {
	return s.listSnapshots(ctx, hostID, name, false)
}

func (s *Service) listSnapshots(ctx context.Context, hostID, name string, withXML bool) ([]Snapshot, error) {
	if err := ValidateName(name); err != nil {
		return nil, err
	}
	res, err := s.run(ctx, hostID, []string{"snapshot-list", name, "--parent"}, 10*time.Second)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", err, strings.TrimSpace(res.Output()))
	}
	currentRes, currentErr := s.run(ctx, hostID, []string{"snapshot-current", name, "--name"}, 10*time.Second)
	current := ""
	if currentErr == nil {
		current = strings.TrimSpace(currentRes.Stdout)
	}
	rows := ParseTable(res.Stdout)
	out := make([]Snapshot, 0, len(rows))
	for _, row := range rows {
		if len(row) == 0 || ValidateName(row[0]) != nil {
			continue
		}
		snapshot := Snapshot{Name: row[0], Kind: "unknown"}
		if len(row) > 1 {
			snapshot.CreatedAt = row[1]
		}
		if len(row) > 2 {
			snapshot.State = row[2]
		}
		if len(row) > 3 && row[3] != "-" && snapshotParentName(row[3]) {
			snapshot.Parent = row[3]
		}
		if snapshot.Name == current {
			snapshot.Current = true
		}
		out = append(out, snapshot)
	}
	if !withXML {
		return orderSnapshots(out), nil
	}
	for i := range out {
		xmlRes, xmlErr := s.run(ctx, hostID, []string{"snapshot-dumpxml", name, "--snapshotname", out[i].Name}, 10*time.Second)
		if xmlErr != nil {
			out[i].XMLError = strings.TrimSpace(xmlRes.Output())
			if out[i].XMLError == "" {
				out[i].XMLError = xmlErr.Error()
			}
			continue
		}
		out[i].XML = xmlRes.Stdout
		kind, parent := snapshotMetadata(xmlRes.Stdout)
		applySnapshotMetadata(&out[i], kind, parent)
	}
	return orderSnapshots(out), nil
}

// applySnapshotMetadata keeps the snapshot-list parent when dumpxml has no
// parent element. Clearing that column makes a parent look like a leaf, and
// snapshot delete then accepts a name that still has children.
func applySnapshotMetadata(item *Snapshot, kind, parent string) {
	if kind != "" {
		item.Kind = kind
	}
	parent = strings.TrimSpace(parent)
	if parent != "" && snapshotParentName(parent) {
		item.Parent = parent
	}
}

// snapshotParentName keeps a parent label that libvirt already accepted.
// ValidateName rejects ".." because new names must not look like paths, but a
// snapshot created before that rule can still appear in the parent column.
// Dropping the row hides the whole tree and skips the duplicate-name check.
func snapshotParentName(name string) bool {
	name = strings.TrimSpace(name)
	if name == "" || name == "-" || !utf8.ValidString(name) || utf8.RuneCountInString(name) > 256 {
		return false
	}
	if strings.ContainsAny(name, "\n\r\x00") {
		return false
	}
	for _, r := range name {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return false
		}
	}
	return true
}

func snapshotMetadata(value string) (string, string) {
	var parsed struct {
		Parent struct {
			Name string `xml:"name"`
		} `xml:"parent"`
		Disks []struct {
			Name     string `xml:"name,attr"`
			Snapshot string `xml:"snapshot,attr"`
		} `xml:"disks>disk"`
		Memory struct {
			Snapshot string `xml:"snapshot,attr"`
		} `xml:"memory"`
	}
	if err := xml.Unmarshal([]byte(value), &parsed); err != nil {
		return "", ""
	}
	external := false
	internal := false
	for _, disk := range parsed.Disks {
		switch strings.ToLower(disk.Snapshot) {
		case "external":
			external = true
		case "internal", "":
			if disk.Name != "" {
				internal = true
			}
		}
	}
	if strings.EqualFold(parsed.Memory.Snapshot, "external") {
		external = true
	}
	kind := "unknown"
	switch {
	case external && internal:
		kind = "mixed"
	case external:
		kind = "external"
	case internal || len(parsed.Disks) > 0:
		kind = "internal"
	}
	return kind, strings.TrimSpace(parsed.Parent.Name)
}

func orderSnapshots(items []Snapshot) []Snapshot {
	byParent := map[string][]Snapshot{}
	for _, item := range items {
		byParent[item.Parent] = append(byParent[item.Parent], item)
	}
	var ordered []Snapshot
	var walk func(parent string, depth int)
	walk = func(parent string, depth int) {
		children := byParent[parent]
		for _, child := range children {
			child.Depth = depth
			ordered = append(ordered, child)
			walk(child.Name, depth+1)
		}
	}
	walk("", 0)
	if len(ordered) != len(items) {
		return items
	}
	return ordered
}

func (s *Service) Detail(ctx context.Context, hostID, name string, includeXML bool) (DomainDetail, error) {
	if err := ValidateName(name); err != nil {
		return DomainDetail{}, err
	}
	detail := DomainDetail{Domain: Domain{Name: name}}
	info, infoErr := s.DomainInfo(ctx, hostID, name)
	if infoErr != nil {
		return detail, infoErr
	}
	detail.Info = info
	detail.Domain = domainFromInfo(name, info)
	var blockErr, ifaceErr, xmlErr, snapshotErr, backupErr, blockErrorErr, memoryErr, eventErr, guestErr, powerErr, addressErr error
	// Names gate snapshot and checkpoint jobs. Read them before the optional
	// guest probes, which share the same libvirt slot limit and can use up
	// the page deadline. An empty list must mean there are no snapshots.
	detail.Snapshots, snapshotErr = s.ListSnapshots(ctx, hostID, name)
	detail.Backups, backupErr = s.ListBackups(ctx, hostID, name)
	var wg sync.WaitGroup
	wg.Add(8)
	go func() {
		defer wg.Done()
		detail.BlockDevs, blockErr = s.BlockDevices(ctx, hostID, name)
	}()
	go func() {
		defer wg.Done()
		detail.Ifaces, ifaceErr = s.Interfaces(ctx, hostID, name)
	}()
	go func() {
		defer wg.Done()
		detail.Addresses, addressErr = s.GuestAddresses(ctx, hostID, name)
	}()
	go func() {
		defer wg.Done()
		detail.BlockErrors, blockErrorErr = s.BlockErrors(ctx, hostID, name)
	}()
	go func() {
		defer wg.Done()
		detail.MemoryStats, memoryErr = s.MemoryStats(ctx, hostID, name)
	}()
	go func() {
		defer wg.Done()
		detail.Events, eventErr = s.RecentEvents(ctx, hostID, name)
	}()
	go func() {
		defer wg.Done()
		detail.GuestAgent, guestErr = s.GuestAgentInfo(ctx, hostID, name)
		detail.AgentOnline = guestErr == nil
	}()
	go func() {
		defer wg.Done()
		detail.PowerRequest, powerErr = s.PowerRequest(ctx, hostID, name)
	}()
	if includeXML {
		wg.Add(1)
		go func() {
			defer wg.Done()
			detail.XML, xmlErr = s.DomainXML(ctx, hostID, name)
		}()
	}
	wg.Wait()
	detail.AgentOnline = guestErr == nil
	detail.BlockList = ParseBlockDevices(detail.BlockDevs)
	// Fill in the current capacity of each resizable disk so the detail
	// page can show it next to the resize form. Lookups are best effort:
	// a failed lookup leaves CapacityBytes at 0 and the page renders "未知".
	var capWg sync.WaitGroup
	for i := range detail.BlockList {
		if detail.BlockList[i].Device != "disk" {
			continue
		}
		if detail.BlockList[i].Type != "file" && detail.BlockList[i].Type != "block" {
			continue
		}
		capWg.Add(1)
		go func(idx int) {
			defer capWg.Done()
			if cap, err := s.BlockDeviceCapacity(ctx, hostID, name, detail.BlockList[idx].Target); err == nil {
				detail.BlockList[idx].CapacityBytes = cap
			}
		}(i)
	}
	capWg.Wait()
	detail.Warnings = detailWarnings(blockErr, ifaceErr, xmlErr, snapshotErr, backupErr, blockErrorErr, memoryErr, eventErr, guestErr, powerErr, addressErr)
	return detail, nil
}

func ParseGuestAddresses(output, source string) []GuestAddress {
	rows := ParseTable(output)
	out := make([]GuestAddress, 0, len(rows))
	for _, row := range rows {
		if len(row) < 4 {
			continue
		}
		address, prefix, ok := strings.Cut(row[3], "/")
		if !ok || net.ParseIP(address) == nil {
			continue
		}
		out = append(out, GuestAddress{Interface: row[0], Protocol: row[2], Address: address, Prefix: prefix, Source: source})
	}
	return out
}

func ParseBlockDevices(output string) []BlockDevice {
	rows := ParseTable(output)
	out := make([]BlockDevice, 0, len(rows))
	for _, row := range rows {
		if len(row) < 4 {
			continue
		}
		device := BlockDevice{Type: row[0], Device: row[1], Target: row[2], Source: row[3]}
		if device.Target == "" {
			continue
		}
		// An empty optical drive reports "-" and still has to stay visible.
		// Other devices without a source are not attached media.
		if device.Source == "-" && !strings.EqualFold(device.Device, "cdrom") {
			continue
		}
		out = append(out, device)
	}
	return out
}

func (s *Service) BlockDeviceCapacity(ctx context.Context, hostID, name, target string) (uint64, error) {
	if err := ValidateName(name); err != nil {
		return 0, err
	}
	if err := ValidateName(target); err != nil {
		return 0, fmt.Errorf("磁盘目标无效: %w", err)
	}
	res, err := s.run(ctx, hostID, []string{"domblkinfo", name, target}, 10*time.Second)
	if err != nil {
		return 0, fmt.Errorf("%w: %s", err, strings.TrimSpace(res.Output()))
	}
	info := canonicalBlockInfo(ParseKeyValue(res.Stdout))
	capacity, err := strconv.ParseUint(strings.TrimSpace(info["Capacity"]), 10, 64)
	if err != nil || capacity == 0 {
		return 0, fmt.Errorf("无法解析磁盘容量")
	}
	return capacity, nil
}

// MaxVCPUs returns the configured maximum vCPU count for a domain, which
// bounds how far the current vCPU count can grow without first raising
// the limit (a shutdown-only change).

// canonicalBlockInfo maps a localized virsh domblkinfo report onto the
// English field names disk grow already reads. zh_CN prints 容量, so a lookup
// of Capacity otherwise refuses a live resize and the page shows 未知.
// English keys pass through. Unknown keys stay so a newer field is not dropped.
func canonicalBlockInfo(info map[string]string) map[string]string {
	labels := map[string]string{
		"容量": "Capacity", "分配": "Allocation", "物理": "Physical",
	}
	out := make(map[string]string, len(info))
	for key, value := range info {
		if canonical, ok := labels[key]; ok {
			key = canonical
		}
		out[key] = value
	}
	return out
}

func (s *Service) MaxVCPUs(ctx context.Context, hostID, name string) (int, error) {
	if err := ValidateName(name); err != nil {
		return 0, err
	}
	res, err := s.run(ctx, hostID, []string{"vcpucount", name, "--maximum", "--config"}, 10*time.Second)
	if err != nil {
		return 0, fmt.Errorf("%w: %s", err, strings.TrimSpace(res.Output()))
	}
	return parseMaxVCPUs(res.Stdout)
}

// parseMaxVCPUs reads the maximum configured vCPU count from
// `virsh vcpucount --maximum --config` output. virsh prints either a bare
// number or the full table; accept both so the parse does not depend on
// which form a libvirt version emits.
func parseMaxVCPUs(output string) (int, error) {
	trimmed := strings.TrimSpace(output)
	if count, err := strconv.Atoi(trimmed); err == nil && count >= 1 {
		return count, nil
	}
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 3 && fields[0] == "maximum" && fields[1] == "config" {
			count, err := strconv.Atoi(fields[2])
			if err != nil || count < 1 {
				return 0, fmt.Errorf("无法解析最大 vCPU 数量")
			}
			return count, nil
		}
	}
	return 0, fmt.Errorf("无法解析最大 vCPU 数量")
}

func (s *Service) PowerRequest(ctx context.Context, hostID, name string) (string, error) {
	if err := ValidateName(name); err != nil {
		return "", err
	}
	res, err := s.run(ctx, hostID, []string{"domstate", "--reason", name}, 10*time.Second)
	if err != nil {
		return "", fmt.Errorf("%w: %s", err, strings.TrimSpace(res.Output()))
	}
	return parsePowerRequest(res.Stdout), nil
}

func parsePowerRequest(output string) string {
	state := strings.ToLower(strings.TrimSpace(output))
	// zh_CN prints the pending ACPI shutdown as "关闭 (用户)". The finished
	// state is "关闭 (关闭)", and its reason is the same word as the state,
	// so a shut-off guest must not match. English reports "in shutdown (user)".
	reason := ""
	phase := state
	if start := strings.LastIndex(state, "("); start >= 0 {
		if end := strings.LastIndex(state, ")"); end > start {
			reason = strings.TrimSpace(state[start+1 : end])
			phase = strings.TrimSpace(state[:start])
		}
	}
	pendingReason := reason == "user" || reason == "shutting down" || reason == "用户" || reason == "关机"
	pendingPhase := phase == "in shutdown" || phase == "paused" || phase == "关闭" || phase == "已暂停"
	if pendingReason && pendingPhase {
		return "guest 已收到 ACPI 关机请求，正在等待操作系统完成关机"
	}
	return ""
}

func guestAgentUnavailable(err error) bool {
	return domainOffline(err) || guestAgentQuiet(err)
}

func guestAgentQuiet(err error) bool {
	if err == nil {
		return false
	}
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "guest agent is not connected") || strings.Contains(message, "客户机代理未连接") || strings.Contains(message, "guest agent is not responding")
}

func domainOffline(err error) bool {
	if err == nil {
		return false
	}
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "domain is not running") || strings.Contains(message, "域未运行") || strings.Contains(message, "域没有在运行")
}

func detailWarnings(blockErr, ifaceErr, xmlErr, snapshotErr, backupErr, blockErrorErr, memoryErr, eventErr, guestErr, powerErr, addressErr error) []string {
	var warnings []string
	if blockErr != nil {
		warnings = append(warnings, "块设备信息读取失败")
	}
	if ifaceErr != nil {
		warnings = append(warnings, "网络接口信息读取失败")
	}
	if xmlErr != nil {
		warnings = append(warnings, "虚拟机 XML 读取失败")
	}
	if snapshotErr != nil {
		warnings = append(warnings, "快照信息读取失败")
	}
	if backupErr != nil {
		warnings = append(warnings, "备份信息读取失败")
	}
	if blockErrorErr != nil && !domainOffline(blockErrorErr) {
		warnings = append(warnings, "块设备错误状态读取失败")
	}
	if memoryErr != nil && !domainOffline(memoryErr) {
		warnings = append(warnings, "guest 内存统计读取失败")
	}
	if eventErr != nil {
		warnings = append(warnings, "近期事件读取失败")
	}
	if guestErr != nil && !guestAgentUnavailable(guestErr) {
		warnings = append(warnings, "guest agent 信息读取失败")
	}
	if powerErr != nil {
		warnings = append(warnings, "电源请求状态读取失败")
	}
	if addressErr != nil && !domainOffline(addressErr) {
		warnings = append(warnings, "客户机 IP 地址读取失败")
	}
	return warnings
}

func (s *Service) ListPools(ctx context.Context, hostID string) ([]Pool, error) {
	res, err := s.runBounded(ctx, hostID, []string{"pool-list", "--all", "--name"}, 10*time.Second)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", err, strings.TrimSpace(res.Output()))
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	names := nonEmptyLines(res.Stdout)
	out := make([]Pool, 0, len(names))
	for _, poolName := range names {
		if ValidateName(poolName) != nil {
			continue
		}
		out = append(out, Pool{Name: poolName})
	}
	forEachIndex(ctx, len(out), 8, func(i int) {
		poolName := out[i].Name
		info, infoErr := s.PoolInfo(ctx, hostID, poolName)
		if infoErr == nil {
			out[i].State = info["State"]
			out[i].Autostart = info["Autostart"]
			out[i].Persistent = info["Persistent"]
			out[i].Capacity = readableCapacity(info["Capacity"])
			out[i].Allocation = readableCapacity(info["Allocation"])
			out[i].Available = readableCapacity(info["Available"])
		}
	})
	return out, nil
}

func (s *Service) PoolInfo(ctx context.Context, hostID, pool string) (map[string]string, error) {
	if err := ValidateName(pool); err != nil {
		return nil, err
	}
	res, err := s.runBounded(ctx, hostID, []string{"pool-info", pool}, 10*time.Second)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", err, strings.TrimSpace(res.Output()))
	}
	return canonicalPoolInfo(ParseKeyValue(res.Stdout)), nil
}

// canonicalNetworkInfo maps a localized virsh net-info report onto the English
// field names the network list already reads. zh_CN prints 活跃：是, so a
// lookup of Active otherwise leaves an up network unmarked and a NIC cannot
// attach to it. English keys pass through. Unknown keys stay so a newer
// field is not dropped.
func canonicalNetworkInfo(info map[string]string) map[string]string {
	labels := map[string]string{
		"名称": "Name", "活跃": "Active", "持久": "Persistent", "自动启动": "Autostart",
		"桥接": "Bridge",
	}
	values := map[string]string{"是": "yes", "否": "no"}
	out := make(map[string]string, len(info))
	for key, value := range info {
		if canonical, ok := labels[key]; ok {
			key = canonical
		}
		if key == "Active" || key == "Persistent" || key == "Autostart" {
			if canonical, ok := values[value]; ok {
				value = canonical
			}
		}
		out[key] = value
	}
	return out
}

// canonicalPoolInfo maps a localized virsh pool-info report onto the English
// field names callers already read. zh_CN prints 状态：运行 and 可用, so a
// lookup of State or Available otherwise misses an active pool and its free
// space. English keys pass through. Unknown keys stay so a newer field is
// not dropped.
func canonicalPoolInfo(info map[string]string) map[string]string {
	labels := map[string]string{
		"名称": "Name", "状态": "State", "持久": "Persistent", "自动启动": "Autostart",
		"容量": "Capacity", "分配": "Allocation", "可用": "Available",
	}
	values := map[string]string{
		"运行": "running", "不活跃": "inactive", "是": "yes", "否": "no",
	}
	out := make(map[string]string, len(info))
	for key, value := range info {
		if canonical, ok := labels[key]; ok {
			key = canonical
		}
		if key == "State" || key == "Persistent" || key == "Autostart" {
			if canonical, ok := values[value]; ok {
				value = canonical
			}
		}
		out[key] = value
	}
	return out
}

// DefaultPoolPath is the target directory of the active autostart directory
// pool, or the only active directory pool when autostart is not set. Callers
// must not assume the pool is named default.
func (s *Service) DefaultPoolPath(ctx context.Context, hostID string) (string, error) {
	pools, err := s.ListPools(ctx, hostID)
	if err != nil {
		return "", err
	}
	var chosen Pool
	for _, pool := range pools {
		if pool.State != "active" && pool.State != "running" {
			continue
		}
		path, pathErr := s.PoolTargetPath(ctx, hostID, pool.Name)
		if pathErr != nil || strings.TrimSpace(path) == "" || !strings.HasPrefix(path, "/") {
			continue
		}
		if pool.Autostart == "yes" {
			return path, nil
		}
		if chosen.Name == "" {
			chosen = pool
		}
	}
	if chosen.Name == "" {
		return "", fmt.Errorf("没有可用的默认存储池")
	}
	return s.PoolTargetPath(ctx, hostID, chosen.Name)
}

func (s *Service) PoolTargetPath(ctx context.Context, hostID, pool string) (string, error) {
	if err := ValidateName(pool); err != nil {
		return "", err
	}
	res, err := s.run(ctx, hostID, []string{"pool-dumpxml", pool}, 10*time.Second)
	if err != nil {
		return "", fmt.Errorf("%w: %s", err, strings.TrimSpace(res.Output()))
	}
	var parsed struct {
		Target struct {
			Path string `xml:"path"`
		} `xml:"target"`
	}
	if err := xml.Unmarshal([]byte(res.Stdout), &parsed); err != nil {
		return "", err
	}
	return parsed.Target.Path, nil
}

func (s *Service) ListVolumes(ctx context.Context, hostID, pool string) ([]Volume, error) {
	if err := ValidateName(pool); err != nil {
		return nil, err
	}
	res, err := s.run(ctx, hostID, []string{"vol-list", pool}, 10*time.Second)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", err, strings.TrimSpace(res.Output()))
	}
	rows := ParseTable(res.Stdout)
	out := make([]Volume, 0, len(rows))
	for _, row := range rows {
		if len(row) == 0 {
			continue
		}
		v := Volume{Pool: pool, Name: row[0]}
		if len(row) > 1 {
			v.Path = row[1]
		}
		out = append(out, v)
	}
	forEachIndex(ctx, len(out), 8, func(i int) {
		if ValidateName(out[i].Name) != nil {
			return
		}
		infoRes, infoErr := s.run(ctx, hostID, []string{"vol-info", "--pool", pool, out[i].Name}, 10*time.Second)
		if infoErr != nil {
			return
		}
		info := canonicalVolumeInfo(ParseKeyValue(infoRes.Stdout))
		out[i].Type = info["Type"]
		out[i].Capacity = readableCapacity(info["Capacity"])
		out[i].Allocation = readableCapacity(info["Allocation"])
		format := ""
		dumpRes, dumpErr := s.run(ctx, hostID, []string{"vol-dumpxml", "--pool", pool, out[i].Name}, 10*time.Second)
		if dumpErr == nil {
			if metadata, parseErr := ParseVolumeXML(dumpRes.Stdout); parseErr == nil {
				format = metadata.Format
			}
		}
		out[i].Filesystem = volumeContainerLabel(format, out[i].Path)
	})
	return out, nil
}

func FilesystemFromPath(path string) string {
	return volumeContainerLabel("", path)
}

// volumeContainerLabel prefers the format stored in the volume definition.
// The file name is only a fallback when that definition has no format. A raw
// volume named disk.qcow2 is a raw container, not QCOW2.
func volumeContainerLabel(format, path string) string {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "qcow2", "qcow":
		return "QCOW2 容器"
	case "raw":
		return "原始磁盘容器"
	case "iso":
		return "ISO 9660 介质"
	case "vmdk":
		return "VMDK 容器"
	case "vdi":
		return "VDI 容器"
	case "qed":
		return "QED 容器"
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".qcow2", ".qcow":
		return "QCOW2 容器"
	case ".raw", ".img":
		return "原始磁盘容器"
	case ".iso":
		return "ISO 9660 介质"
	case ".vmdk":
		return "VMDK 容器"
	case ".vdi":
		return "VDI 容器"
	default:
		if path == "" {
			return "-"
		}
		return "未知容器"
	}
}

// canonicalVolumeInfo maps a localized virsh vol-info report onto the English
// field names the storage page reads. zh_CN prints 容量 and 类型：文件, so a
// lookup of Capacity leaves the size blank and a type of 文件 never matches
// file. The page then hides resize for a real file volume. English keys and
// values pass through. Unknown keys stay so a newer field is not dropped.
func canonicalVolumeInfo(info map[string]string) map[string]string {
	labels := map[string]string{
		"名称": "Name", "类型": "Type", "容量": "Capacity", "分配": "Allocation",
	}
	types := map[string]string{
		"文件": "file", "块": "block", "目录": "dir", "网络": "network",
	}
	out := make(map[string]string, len(info))
	for key, value := range info {
		if canonical, ok := labels[key]; ok {
			key = canonical
		}
		if key == "Type" {
			if canonical, ok := types[value]; ok {
				value = canonical
			}
		}
		out[key] = value
	}
	return out
}

func readableCapacity(value string) string {
	fields := strings.Fields(strings.TrimSpace(value))
	if len(fields) < 2 {
		return value
	}
	number, err := strconv.ParseFloat(strings.ReplaceAll(fields[0], ",", ""), 64)
	if err != nil || number < 0 {
		return value
	}
	// virsh prints both "1.00 GiB" and the shorter "1 GiB". A three-letter
	// unit used to fall through and the storage page then hid the number.
	unit := strings.TrimSuffix(strings.ToLower(fields[1]), "ib")
	multiplier := map[string]float64{"b": 1, "bytes": 1, "k": 1024, "m": 1024 * 1024, "g": 1024 * 1024 * 1024, "t": 1024 * 1024 * 1024 * 1024}
	scale, ok := multiplier[unit]
	if !ok {
		return value
	}
	scaled := number * scale
	if scaled > float64(^uint64(0)) {
		return value
	}
	return humanBytes(uint64(scaled))
}

func humanBytes(value uint64) string {
	// virsh and memory stats count 1024-based units. Label them GiB, not GB,
	// so a 1 GiB volume is not presented as a decimal gigabyte.
	units := []string{"B", "KiB", "MiB", "GiB", "TiB", "PiB"}
	size := float64(value)
	index := 0
	for size >= 1024 && index < len(units)-1 {
		size /= 1024
		index++
	}
	if index == 0 {
		return fmt.Sprintf("%d %s", value, units[index])
	}
	return fmt.Sprintf("%.1f %s", size, units[index])
}

// NetworkUsers returns virtual machines whose persistent or inactive XML
// still attaches an interface to the named libvirt network. A host bridge
// with the same name is ignored. Callers use this to refuse stopping or
// deleting a network that guests still reference. One unreadable domain fails
// the check so a guest is never treated as detached by accident.
func (s *Service) NetworkUsers(ctx context.Context, hostID, networkName string) ([]string, error) {
	return networkUsers(ctx, networkName, func(ctx context.Context) ([]Domain, error) {
		return s.ListDomains(ctx, hostID)
	}, func(ctx context.Context, name string) (string, error) {
		return s.domainNetworkXML(ctx, hostID, name)
	})
}

// domainNetworkXML combines the inactive definition with the effective
// definition. The default dumpxml of a running guest is its live config, so
// a hot-plugged interface is visible there, while a shut-off guest keeps the
// interface only in the inactive XML.
func (s *Service) domainNetworkXML(ctx context.Context, hostID, name string) (string, error) {
	inactive, err := s.inactiveDomainXML(ctx, hostID, name)
	if err != nil {
		return "", err
	}
	effective, err := s.domainXML(ctx, hostID, name, false)
	if err != nil {
		return "", err
	}
	return inactive + "\n" + effective, nil
}

func (s *Service) inactiveDomainXML(ctx context.Context, hostID, name string) (string, error) {
	if err := ValidateName(name); err != nil {
		return "", err
	}
	res, err := s.run(ctx, hostID, []string{"dumpxml", "--inactive", name}, 10*time.Second)
	if err != nil {
		return "", fmt.Errorf("%w: %s", err, strings.TrimSpace(res.Output()))
	}
	return res.Stdout, nil
}

func networkUsers(ctx context.Context, networkName string, list func(context.Context) ([]Domain, error), xmlOf func(context.Context, string) (string, error)) ([]string, error) {
	if err := ValidateName(networkName); err != nil {
		return nil, err
	}
	domains, err := list(ctx)
	if err != nil {
		return nil, err
	}
	users := make([]string, len(domains))
	errs := make([]error, len(domains))
	forEachIndex(ctx, len(domains), 8, func(i int) {
		xmlText, xmlErr := xmlOf(ctx, domains[i].Name)
		if xmlErr != nil {
			errs[i] = xmlErr
			return
		}
		if DomainUsesNetwork(xmlText, networkName) {
			users[i] = domains[i].Name
		}
	})
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	for _, xmlErr := range errs {
		if xmlErr != nil {
			return nil, xmlErr
		}
	}
	out := make([]string, 0, len(users))
	for _, name := range users {
		if name != "" {
			out = append(out, name)
		}
	}
	return out, nil
}

// PoolUsers returns virtual machines whose inactive XML, live XML, snapshot
// chain, or qcow2 backing file still names a volume in this pool. An active
// pool is refused before the scan: virsh pool-undefine only accepts an
// inactive pool, and stopping it is a separate action. One unreadable volume
// or domain fails the check so a missing dump is never treated as an unused
// pool.
func (s *Service) PoolUsers(ctx context.Context, hostID, pool string) ([]string, error) {
	if err := ValidateName(pool); err != nil {
		return nil, fmt.Errorf("存储池名称无效")
	}
	info, err := s.PoolInfo(ctx, hostID, pool)
	if err != nil {
		return nil, err
	}
	state := strings.ToLower(strings.TrimSpace(info["State"]))
	if state == "running" || state == "active" {
		return nil, ErrPoolActive
	}
	return s.PoolVolumeUsers(ctx, hostID, pool)
}

// PoolVolumeUsers returns guests that still reference a volume in the pool.
// It does not refuse an active pool, so stopping a pool can use the same
// scan as deleting one. One unreadable volume or domain fails the check.
// An inactive pool is started only for the scan and stopped again. A pool
// that was already active stays running.
func (s *Service) PoolVolumeUsers(ctx context.Context, hostID, pool string) ([]string, error) {
	if err := ValidateName(pool); err != nil {
		return nil, fmt.Errorf("存储池名称无效")
	}
	info, err := s.PoolInfo(ctx, hostID, pool)
	if err != nil {
		return nil, err
	}
	state := strings.ToLower(strings.TrimSpace(info["State"]))
	if state != "running" && state != "active" {
		if _, err := s.runWithAccess(ctx, hostID, []string{"pool-start", pool}, 30*time.Second, false); err != nil {
			return nil, err
		}
		defer func() {
			_, _ = s.runWithAccess(context.WithoutCancel(ctx), hostID, []string{"pool-destroy", pool}, 30*time.Second, false)
		}()
	}
	volumes, err := s.ListVolumes(ctx, hostID, pool)
	if err != nil {
		return nil, err
	}
	paths := make([]string, 0, len(volumes))
	seenPath := map[string]struct{}{}
	for _, volume := range volumes {
		path := cleanVolumePath(volume.Path)
		if path == "" {
			continue
		}
		if _, ok := seenPath[path]; ok {
			continue
		}
		seenPath[path] = struct{}{}
		paths = append(paths, path)
	}
	if len(paths) == 0 {
		return nil, nil
	}
	return poolReferenceUsers(ctx, paths, func(ctx context.Context) ([]Domain, error) {
		return s.ListDomains(ctx, hostID)
	}, func(ctx context.Context, name string) (string, error) {
		return s.domainNetworkXML(ctx, hostID, name)
	}, func(ctx context.Context, name string) ([]string, error) {
		return s.snapshotXMLs(ctx, hostID, name)
	}, func(ctx context.Context, _ string, disk string) ([]string, error) {
		return s.imageBackingChain(ctx, hostID, disk)
	}, func(ctx context.Context, poolName, volumeName string) (string, error) {
		return s.volumePath(ctx, hostID, poolName, volumeName)
	})
}

// VolumeUsers returns virtual machines whose inactive or current disk XML
// still names this volume. A direct attachment and a snapshot backing file
// both count. One unreadable domain fails the check so a missing dump is
// never treated as an unused volume.
func (s *Service) VolumeUsers(ctx context.Context, hostID, pool, volume string) ([]string, error) {
	if err := ValidateName(pool); err != nil || ValidateName(volume) != nil {
		return nil, fmt.Errorf("卷名称无效")
	}
	volumes, err := s.ListVolumes(ctx, hostID, pool)
	if err != nil {
		return nil, err
	}
	path := ""
	for _, item := range volumes {
		if item.Name == volume {
			path = item.Path
			break
		}
	}
	path = cleanVolumePath(path)
	if path == "" {
		return nil, fmt.Errorf("卷路径无效")
	}
	refs, err := s.VolumeReferences(ctx, hostID, []string{path})
	if err != nil {
		return nil, err
	}
	seen := map[string]struct{}{}
	out := make([]string, 0, len(refs[path]))
	for _, item := range refs[path] {
		if item.VM == "" {
			continue
		}
		if _, ok := seen[item.VM]; ok {
			continue
		}
		seen[item.VM] = struct{}{}
		out = append(out, item.VM)
	}
	chainUsers, err := s.backingChainUsers(ctx, hostID, path)
	if err != nil {
		return nil, err
	}
	for _, name := range chainUsers {
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		out = append(out, name)
	}
	return out, nil
}

// backingChainUsers reports guests whose active disk image names this file in
// its qcow2 backing chain. Domain XML only records the top image, so a base
// volume would otherwise look unused and vol-delete would remove it.
func (s *Service) backingChainUsers(ctx context.Context, hostID, volumePath string) ([]string, error) {
	domains, err := s.ListDomains(ctx, hostID)
	if err != nil {
		return nil, err
	}
	users := make([]string, len(domains))
	errs := make([]error, len(domains))
	forEachIndex(ctx, len(domains), 4, func(i int) {
		name := domains[i].Name
		xmlText, xmlErr := s.domainNetworkXML(ctx, hostID, name)
		if xmlErr != nil {
			errs[i] = xmlErr
			return
		}
		for _, disk := range volumeDiskPaths(xmlText) {
			chain, chainErr := s.imageBackingChain(ctx, hostID, disk)
			if chainErr != nil {
				errs[i] = chainErr
				return
			}
			for _, item := range chain {
				if item == volumePath {
					users[i] = name
					return
				}
			}
		}
	})
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	for _, item := range errs {
		if item != nil {
			return nil, item
		}
	}
	out := make([]string, 0, len(users))
	for _, name := range users {
		if name != "" {
			out = append(out, name)
		}
	}
	return out, nil
}

func (s *Service) imageBackingChain(ctx context.Context, hostID, imagePath string) ([]string, error) {
	imagePath = cleanVolumePath(imagePath)
	if imagePath == "" {
		return nil, nil
	}
	host, err := s.store.GetHost(ctx, hostID)
	if err != nil {
		return nil, err
	}
	request, err := hostToolRequest(s.cipher, host, "qemu-img", []string{"info", "--backing-chain", imagePath}, true, 15*time.Second)
	if err != nil {
		return nil, err
	}
	res, err := s.runner.Run(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", err, strings.TrimSpace(res.Output()))
	}
	return backingFilesFromInfo(res.Stdout), nil
}

// VolumeReferences maps each absolute volume path to the guests that still
// name it in inactive XML, live XML, or a snapshot chain. One unreadable
// domain or snapshot fails the scan.
func (s *Service) VolumeReferences(ctx context.Context, hostID string, paths []string) (map[string][]VolumeReference, error) {
	return volumeReferences(ctx, paths, func(ctx context.Context) ([]Domain, error) {
		return s.ListDomains(ctx, hostID)
	}, func(ctx context.Context, name string) (string, error) {
		return s.domainNetworkXML(ctx, hostID, name)
	}, func(ctx context.Context, name string) ([]string, error) {
		return s.snapshotXMLs(ctx, hostID, name)
	}, func(ctx context.Context, poolName, volumeName string) (string, error) {
		return s.volumePath(ctx, hostID, poolName, volumeName)
	})
}

func (s *Service) volumePath(ctx context.Context, hostID, pool, volume string) (string, error) {
	if err := ValidateName(pool); err != nil || ValidateName(volume) != nil {
		return "", fmt.Errorf("卷名称无效")
	}
	res, err := s.run(ctx, hostID, []string{"vol-path", "--pool", pool, volume}, 10*time.Second)
	if err != nil {
		return "", fmt.Errorf("读取存储卷路径失败: %s", strings.TrimSpace(res.Output()))
	}
	path := ""
	for _, line := range strings.Split(res.Stdout, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			path = line
		}
	}
	if cleanVolumePath(path) == "" {
		return "", fmt.Errorf("卷路径无效")
	}
	return path, nil
}

func (s *Service) snapshotXMLs(ctx context.Context, hostID, name string) ([]string, error) {
	snapshots, err := s.ListSnapshots(ctx, hostID, name)
	if err != nil {
		return nil, err
	}
	xmls := make([]string, 0, len(snapshots))
	for _, snapshot := range snapshots {
		if strings.TrimSpace(snapshot.XML) == "" {
			detail := snapshot.XMLError
			if detail == "" {
				detail = "快照定义不可用"
			}
			return nil, fmt.Errorf("无法读取快照 %s: %s", snapshot.Name, detail)
		}
		xmls = append(xmls, snapshot.XML)
	}
	return xmls, nil
}

func (s *Service) ListNetworkNames(ctx context.Context, hostID string) ([]string, error) {
	res, err := s.run(ctx, hostID, []string{"net-list", "--all", "--name"}, 10*time.Second)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", err, strings.TrimSpace(res.Output()))
	}
	names := nonEmptyLines(res.Stdout)
	out := make([]string, 0, len(names))
	for _, networkName := range names {
		if ValidateName(networkName) != nil {
			continue
		}
		out = append(out, networkName)
	}
	return out, nil
}

// NetworkXML returns the persistent definition of one virtual network.
func (s *Service) NetworkXML(ctx context.Context, hostID, name string) (string, error) {
	if err := ValidateName(name); err != nil {
		return "", err
	}
	res, err := s.run(ctx, hostID, []string{"net-dumpxml", name}, 10*time.Second)
	if err != nil {
		return "", fmt.Errorf("%w: %s", err, strings.TrimSpace(res.Output()))
	}
	return res.Stdout, nil
}

func (s *Service) ListNetworks(ctx context.Context, hostID string) ([]Network, error) {
	names, err := s.ListNetworkNames(ctx, hostID)
	if err != nil {
		return nil, err
	}
	out := make([]Network, 0, len(names))
	for _, networkName := range names {
		out = append(out, Network{Name: networkName})
	}
	forEachIndex(ctx, len(out), 8, func(i int) {
		networkName := out[i].Name
		infoRes, infoErr := s.run(ctx, hostID, []string{"net-info", networkName}, 10*time.Second)
		if infoErr == nil {
			info := canonicalNetworkInfo(ParseKeyValue(infoRes.Stdout))
			if info["Active"] == "yes" {
				out[i].State = "active"
			} else if info["Active"] == "no" {
				out[i].State = "inactive"
			}
			out[i].Autostart = info["Autostart"]
			out[i].Persistent = info["Persistent"]
		}
	})
	return out, nil
}

// HostResourceStats collects the three node-level measurements used by the
// operations workbench. The queries are independent and run concurrently, but
// any one of them may fail without hiding the other usable measurements.
func (s *Service) HostResourceStats(ctx context.Context, hostID string) HostResourceStats {
	stats := HostResourceStats{
		NodeInfo:    make(map[string]string),
		CPUStats:    make(map[string]string),
		MemoryStats: make(map[string]string),
	}
	type query struct {
		index   int
		args    []string
		target  *map[string]string
		label   string
		timeout time.Duration
	}
	queries := []query{
		{index: 0, args: []string{"nodeinfo"}, target: &stats.NodeInfo, label: "节点信息", timeout: 12 * time.Second},
		{index: 1, args: []string{"nodecpustats", "--percent"}, target: &stats.CPUStats, label: "节点 CPU 统计", timeout: 12 * time.Second},
		{index: 2, args: []string{"nodememstats"}, target: &stats.MemoryStats, label: "节点内存统计", timeout: 12 * time.Second},
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	var warnings [3]string
	for _, item := range queries {
		wg.Add(1)
		go func(item query) {
			defer wg.Done()
			res, err := s.runBounded(ctx, hostID, item.args, item.timeout)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				warnings[item.index] = item.label + "读取失败"
				return
			}
			*item.target = canonicalHostStats(ParseKeyValue(res.Stdout))
		}(item)
	}
	wg.Wait()
	for _, warning := range warnings {
		if warning != "" {
			stats.Warnings = append(stats.Warnings, warning)
		}
	}
	return stats
}

// canonicalHostStats maps a localized virsh node report onto the English
// field names the operations page already reads. zh_CN prints 闲置 instead of
// idle and 内存大小 instead of Memory size, so a lookup of those keys otherwise
// leaves CPU use and host memory unavailable. English keys pass through.
// Unknown keys stay so a newer field is not dropped.
func canonicalHostStats(info map[string]string) map[string]string {
	labels := map[string]string{
		"CPU 型号": "CPU model", "CPU": "CPU(s)", "CPU 频率": "CPU frequency",
		"CPU socket": "CPU socket(s)", "每个 socket 的内核数": "Core(s) per socket",
		"每个内核的线程数": "Thread(s) per core", "NUMA 单元": "NUMA cell(s)",
		"内存大小": "Memory size",
		"闲置":   "idle", "用户": "user", "系统": "system", "客户机": "guest", "用法": "usage",
	}
	out := make(map[string]string, len(info))
	for key, value := range info {
		if canonical, ok := labels[key]; ok {
			key = canonical
		}
		out[key] = value
	}
	return out
}

// DomainStats returns resource usage for every domain in one libvirt query.
// Shut-off domains still report cumulative CPU time, balloon limits, and block
// capacity. Omitting a state filter keeps that row instead of dropping it.
func (s *Service) DomainStats(ctx context.Context, hostID string) ([]DomainResourceStats, error) {
	args := []string{"domstats", "--state", "--cpu-total", "--vcpu", "--balloon", "--block", "--interface"}
	res, err := s.runBounded(ctx, hostID, args, 20*time.Second)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", err, strings.TrimSpace(res.Output()))
	}
	return ParseDomainStats(res.Stdout), nil
}

// ParseDomainStats parses the key=value blocks emitted by virsh domstats.
// Unknown keys are ignored so newer libvirt releases and optional statistics
// can be added without breaking the resource view.
func ParseDomainStats(output string) []DomainResourceStats {
	var out []DomainResourceStats
	var current *DomainResourceStats
	values := make(map[string]string)
	flush := func() {
		if current == nil {
			return
		}
		if state, ok := values["state.state"]; ok {
			current.State = domainStateName(state)
		}
		if value, ok := values["balloon.maximum"]; ok {
			current.BalloonMaximum, _ = strconv.ParseUint(value, 10, 64)
		}
		if value, ok := values["balloon.usable"]; ok {
			current.BalloonUsable, _ = strconv.ParseUint(value, 10, 64)
		}
		if value, ok := values["balloon.available"]; ok {
			current.BalloonAvailable, _ = strconv.ParseUint(value, 10, 64)
		}
		if value, ok := values["balloon.current"]; ok {
			current.BalloonCurrent, _ = strconv.ParseUint(value, 10, 64)
		}
		if value, ok := values["balloon.unused"]; ok {
			current.BalloonUnused, _ = strconv.ParseUint(value, 10, 64)
		}
		if value, ok := values["balloon.rss"]; ok {
			current.BalloonRSS, _ = strconv.ParseUint(value, 10, 64)
		}
		if value, ok := values["cpu.time"]; ok {
			current.CPUTimeNanos, _ = strconv.ParseUint(value, 10, 64)
		}
		if value, ok := values["vcpu.current"]; ok {
			current.VCPUs, _ = strconv.Atoi(value)
		}
		// domstats --cpu-total does not print vcpu.current. Count the
		// per-vCPU state lines, or the chart treats an 8-vCPU guest as one.
		if current.VCPUs < 1 {
			current.VCPUs = countedVCPUs(values)
		}
		for key, value := range values {
			if strings.HasPrefix(key, "block.") && strings.HasSuffix(key, ".capacity") {
				parsed, _ := strconv.ParseUint(value, 10, 64)
				current.BlockCapacity += parsed
			}
			if strings.HasPrefix(key, "block.") && strings.HasSuffix(key, ".allocation") {
				parsed, _ := strconv.ParseUint(value, 10, 64)
				current.BlockAllocation += parsed
			}
			if strings.HasPrefix(key, "block.") && strings.HasSuffix(key, ".physical") {
				parsed, _ := strconv.ParseUint(value, 10, 64)
				current.BlockPhysical += parsed
			}
			if strings.HasPrefix(key, "block.") && strings.HasSuffix(key, ".rd.bytes") {
				parsed, _ := strconv.ParseUint(value, 10, 64)
				current.BlockReadBytes += parsed
			}
			if strings.HasPrefix(key, "block.") && strings.HasSuffix(key, ".wr.bytes") {
				parsed, _ := strconv.ParseUint(value, 10, 64)
				current.BlockWriteBytes += parsed
			}
			if strings.HasPrefix(key, "net.") && strings.HasSuffix(key, ".rx.bytes") {
				parsed, _ := strconv.ParseUint(value, 10, 64)
				current.NetRxBytes += parsed
			}
			if strings.HasPrefix(key, "net.") && strings.HasSuffix(key, ".tx.bytes") {
				parsed, _ := strconv.ParseUint(value, 10, 64)
				current.NetTxBytes += parsed
			}
		}
		out = append(out, *current)
		values = make(map[string]string)
	}
	for _, raw := range strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "Domain: '") && strings.HasSuffix(line, "'") {
			flush()
			name := strings.TrimSuffix(strings.TrimPrefix(line, "Domain: '"), "'")
			if ValidateName(name) != nil {
				current = nil
				continue
			}
			current = &DomainResourceStats{Name: name}
			continue
		}
		if current == nil {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if ok {
			values[strings.TrimSpace(key)] = strings.TrimSpace(value)
		}
	}
	flush()
	return out
}

func countedVCPUs(values map[string]string) int {
	count := 0
	for key := range values {
		if strings.HasPrefix(key, "vcpu.") && strings.HasSuffix(key, ".state") {
			count++
		}
	}
	return count
}

func domainStateName(code string) string {
	switch strings.TrimSpace(code) {
	case "1":
		return "running"
	case "2":
		return "blocked"
	case "3":
		return "paused"
	case "4":
		return "shutdown"
	case "5":
		return "shut off"
	case "6":
		return "crashed"
	case "7":
		return "pmsuspended"
	default:
		return "unknown"
	}
}

func parseKiBValue(value string) uint64 {
	fields := strings.Fields(value)
	if len(fields) == 0 || (len(fields) > 1 && fields[1] != "KiB") {
		return 0
	}
	parsed, _ := strconv.ParseUint(fields[0], 10, 64)
	return parsed
}

// forEachIndex runs at most workers callbacks at once and keeps the worker
// goroutine count bounded even when a host exposes thousands of domains or
// pools. Results are written by index, so output order remains deterministic.
func forEachIndex(ctx context.Context, count, workers int, fn func(int)) {
	if count <= 0 {
		return
	}
	if workers < 1 {
		workers = 1
	}
	if workers > count {
		workers = count
	}
	jobs := make(chan int)
	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			for i := range jobs {
				if ctx.Err() != nil {
					continue
				}
				fn(i)
			}
		}()
	}
	for i := 0; i < count; i++ {
		select {
		case <-ctx.Done():
			close(jobs)
			wg.Wait()
			return
		case jobs <- i:
		}
	}
	close(jobs)
	wg.Wait()
}

type domainXML struct {
	Devices struct {
		Graphics []graphicsXML `xml:"graphics"`
	} `xml:"devices"`
}

type graphicsXML struct {
	Type      string `xml:"type,attr"`
	Port      int    `xml:"port,attr"`
	TLSPort   int    `xml:"tlsPort,attr"`
	Autoport  string `xml:"autoport,attr"`
	Listen    string `xml:"listen,attr"`
	Passwd    string `xml:"passwd,attr"`
	Listeners []struct {
		Type    string `xml:"type,attr"`
		Address string `xml:"address,attr"`
	} `xml:"listen"`
}

func (s *Service) Console(ctx context.Context, hostID, name string) (Console, error) {
	xmlText, err := s.DomainXMLSecure(ctx, hostID, name)
	if err != nil {
		return Console{}, err
	}
	var doc domainXML
	if err := xml.Unmarshal([]byte(xmlText), &doc); err != nil {
		return Console{}, fmt.Errorf("解析虚拟机 XML 失败: %w", err)
	}
	var candidates []graphicsXML
	for _, g := range doc.Devices.Graphics {
		if g.Type == "vnc" {
			candidates = append(candidates, g)
		}
	}
	if len(candidates) == 0 {
		for _, g := range doc.Devices.Graphics {
			return Console{Type: g.Type}, fmt.Errorf("当前 Web 控制台仅支持 VNC，虚拟机提供的是 %s", g.Type)
		}
		return Console{}, fmt.Errorf("虚拟机未配置图形控制台")
	}
	g := candidates[0]
	address := graphicsAddress(g)
	if g.Port <= 0 {
		return Console{}, fmt.Errorf("VNC 端口尚未分配，请先启动虚拟机")
	}
	return Console{Type: "vnc", Address: address, Port: g.Port, Password: g.Passwd}, nil
}

// SPICE returns the first SPICE display, including its password. Callers must
// keep that password out of logs and pages unless the user is downloading the
// virt-viewer connection file.
func (s *Service) SPICE(ctx context.Context, hostID, name string) (Console, error) {
	xmlText, err := s.DomainXMLSecure(ctx, hostID, name)
	if err != nil {
		return Console{}, err
	}
	var doc domainXML
	if err := xml.Unmarshal([]byte(xmlText), &doc); err != nil {
		return Console{}, fmt.Errorf("解析虚拟机 XML 失败: %w", err)
	}
	for _, g := range doc.Devices.Graphics {
		if g.Type != "spice" {
			continue
		}
		if g.Port <= 0 && g.TLSPort <= 0 {
			return Console{Type: "spice"}, fmt.Errorf("SPICE 端口尚未分配，请先启动虚拟机")
		}
		return Console{Type: "spice", Address: graphicsAddress(g), Port: g.Port, TLSPort: g.TLSPort, Password: g.Passwd}, nil
	}
	return Console{}, fmt.Errorf("虚拟机未配置 SPICE 控制台")
}

func graphicsAddress(g graphicsXML) string {
	address := g.Listen
	for _, l := range g.Listeners {
		if l.Address != "" {
			address = l.Address
			break
		}
	}
	if address == "" {
		return "127.0.0.1"
	}
	return address
}

func (s *Service) Screenshot(ctx context.Context, hostID, name string) ([]byte, error) {
	if err := ValidateName(name); err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "wvc-screenshot-")
	if err != nil {
		return nil, fmt.Errorf("创建截图临时目录失败: %w", err)
	}
	defer os.RemoveAll(dir)
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("打开截图临时目录失败: %w", err)
	}
	defer root.Close()
	file, err := root.Create("screen.png")
	if err != nil {
		return nil, fmt.Errorf("创建截图临时文件失败: %w", err)
	}
	if err := file.Close(); err != nil {
		return nil, err
	}
	res, err := s.runWithAccess(ctx, hostID, []string{"screenshot", name, filepath.Join(dir, "screen.png")}, 15*time.Second, false)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", err, strings.TrimSpace(res.Output()))
	}
	data, err := root.ReadFile("screen.png")
	if err != nil {
		return nil, fmt.Errorf("读取虚拟机截图失败: %w", err)
	}
	if !pngSignature(data) || len(data) > maxScreenshotBytes {
		return nil, fmt.Errorf("虚拟机截图无效")
	}
	return data, nil
}

func pngSignature(data []byte) bool {
	return len(data) >= 8 && bytes.Equal(data[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})
}

func ValidateName(name string) error {
	if name == "" || !utf8.ValidString(name) || utf8.RuneCountInString(name) > 256 {
		return fmt.Errorf("名称长度无效")
	}
	if name == "." || name == ".." || strings.TrimSpace(name) != name || strings.HasPrefix(name, "-") || strings.ContainsAny(name, `/\\`) || strings.Contains(name, ":") {
		return fmt.Errorf("名称包含非法字符")
	}
	for _, r := range name {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return fmt.Errorf("名称包含不可见控制字符")
		}
	}
	return nil
}

func nonEmptyLines(output string) []string {
	var lines []string
	for _, line := range strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

var tableColumnSeparator = regexp.MustCompile(`\s{2,}`)
var tableHeaderCell = regexp.MustCompile(`\S+(?: \S+)*`)
var tableHeaderGap = regexp.MustCompile(`\s{2,}`)

func ParseTable(output string) [][]string {
	lines := strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n")
	start := 0
	header := ""
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "---") {
			start = i + 1
			for j := i - 1; j >= 0; j-- {
				if strings.TrimSpace(lines[j]) != "" {
					header = lines[j]
					break
				}
			}
			break
		}
	}
	columnStarts := tableColumnPositions(header)
	var rows [][]string
	for _, line := range lines[start:] {
		line = strings.TrimRight(line, "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		var fields []string
		if len(columnStarts) > 1 {
			fields = splitFixedColumns(line, columnStarts)
		} else {
			fields = tableColumnSeparator.Split(trimmed, -1)
			for i := range fields {
				fields[i] = strings.TrimSpace(fields[i])
			}
		}
		if len(fields) < 2 {
			fields = strings.Fields(trimmed)
		}
		if len(fields) < 2 {
			continue
		}
		rows = append(rows, fields)
	}
	return rows
}

// libvirt renders tables with padding derived from the widest cell, not with
// a fixed delimiter. Using the header's column offsets preserves repeated and
// leading spaces inside names, snapshot descriptions, and storage paths.
func tableColumnPositions(header string) []int {
	trimmed := strings.TrimRight(header, " \t")
	// A localized header can be two wide labels separated by one gap, such
	// as " 名称   路径". The word regex treats that whole line as one cell
	// because neither label contains ASCII spaces, and the data row is then
	// cut inside the path. Split on the same wide gap virsh uses between
	// columns. Single spaces stay inside a label such as "Creation Time".
	if gaps := tableHeaderGap.FindAllStringIndex(trimmed, -1); len(gaps) > 0 {
		positions := []int{0}
		for _, gap := range gaps {
			positions = append(positions, displayWidth(trimmed[:gap[1]]))
		}
		return positions
	}
	matches := tableHeaderCell.FindAllStringIndex(trimmed, -1)
	positions := make([]int, 0, len(matches))
	for _, match := range matches {
		if strings.TrimSpace(header[match[0]:match[1]]) != "" {
			positions = append(positions, match[0])
		}
	}
	return positions
}

func displayWidth(value string) int {
	width := 0
	for _, r := range value {
		width += runeDisplayWidth(r)
	}
	return width
}

func splitFixedColumns(line string, starts []int) []string {
	fields := make([]string, len(starts))
	// virsh pads columns by display width. A CJK cell is two columns wide
	// but more than two bytes, so byte offsets cut the name in half and the
	// row is dropped. Walk the line by column width instead.
	type span struct{ start, end int }
	cols := make([]span, len(starts))
	width := 0
	bytePos := 0
	next := 0
	for _, r := range line {
		for next < len(starts) && width >= starts[next] {
			cols[next].start = bytePos
			next++
		}
		size := utf8.RuneLen(r)
		width += runeDisplayWidth(r)
		bytePos += size
		if next > 0 {
			cols[next-1].end = bytePos
		}
	}
	for i := range cols {
		if cols[i].start < 0 || cols[i].start > len(line) || cols[i].end < cols[i].start || cols[i].end > len(line) {
			continue
		}
		fields[i] = strings.TrimSpace(line[cols[i].start:cols[i].end])
	}
	return fields
}

func runeDisplayWidth(r rune) int {
	if r == 0 || r < 32 || r == 0x7f {
		return 0
	}
	if unicode.Is(unicode.Mn, r) {
		return 0
	}
	if isWideRune(r) {
		return 2
	}
	return 1
}

func isWideRune(r rune) bool {
	return (r >= 0x1100 && r <= 0x115F) ||
		(r >= 0x2329 && r <= 0x232A) ||
		(r >= 0x2E80 && r <= 0xA4CF) ||
		(r >= 0xAC00 && r <= 0xD7A3) ||
		(r >= 0xF900 && r <= 0xFAFF) ||
		(r >= 0xFE10 && r <= 0xFE19) ||
		(r >= 0xFE30 && r <= 0xFE6F) ||
		(r >= 0xFF00 && r <= 0xFF60) ||
		(r >= 0xFFE0 && r <= 0xFFE6) ||
		(r >= 0x1F300 && r <= 0x1F64F) ||
		(r >= 0x1F900 && r <= 0x1F9FF) ||
		(r >= 0x20000 && r <= 0x3FFFD)
}

func ParseKeyValue(output string) map[string]string {
	out := make(map[string]string)
	for _, line := range strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n") {
		// zh_CN virsh prints a fullwidth colon, so "容量： 64.00 MiB" has no
		// ASCII separator. Treating that colon as the same delimiter keeps
		// the size instead of dropping the line.
		line = strings.ReplaceAll(line, "：", ":")
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		if key != "" {
			out[key] = strings.TrimSpace(value)
		}
	}
	return out
}

// RunReadOnly executes a bounded read-only virsh command for diagnostics that
// should be shown immediately instead of being queued as a mutating job.
func (s *Service) RunReadOnly(ctx context.Context, hostID string, args []string, timeout time.Duration) (command.Result, error) {
	if len(args) == 0 {
		return command.Result{}, fmt.Errorf("诊断命令为空")
	}
	return s.run(ctx, hostID, args, timeout)
}

func (s *Service) RunQMPQuery(ctx context.Context, hostID string, args []string, timeout time.Duration) (command.Result, error) {
	if len(args) != 4 || args[0] != "qemu-monitor-command" || args[2] != "--pretty" || (args[3] != `{"execute":"query-status"}` && args[3] != `{"execute":"query-block"}`) {
		return command.Result{}, fmt.Errorf("QMP 查询参数无效")
	}
	if err := ValidateName(args[1]); err != nil {
		return command.Result{}, err
	}
	return s.runWithAccess(ctx, hostID, args, timeout, false)
}

func formatMemoryStats(output string) (string, error) {
	labels := map[string]string{
		"actual": "当前分配", "swap_in": "换入页", "swap_out": "换出页",
		"major_fault": "主缺页", "minor_fault": "次缺页", "unused": "客户机未使用",
		"available": "客户机可用", "usable": "客户机可用", "rss": "宿主机 RSS",
		"last_update": "最近更新时间",
	}
	var lines []string
	for _, raw := range strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			lines = append(lines, line)
			continue
		}
		key := strings.ToLower(fields[0])
		number, err := strconv.ParseUint(fields[1], 10, 64)
		label := labels[key]
		if label == "" {
			label = fields[0]
		}
		switch {
		case err != nil:
			lines = append(lines, label+": "+strings.Join(fields[1:], " "))
		case key == "swap_in" || key == "swap_out" || key == "major_fault" || key == "minor_fault":
			lines = append(lines, fmt.Sprintf("%s: %d", label, number))
		case key == "last_update":
			if number == 0 {
				// QEMU reports 0 until the guest agent has supplied a statistic.
				// Formatting that as the Unix epoch looks like a real sample.
				lines = append(lines, label+": 客户机尚未上报")
				continue
			}
			if number > uint64(maxInt64) {
				return "", fmt.Errorf("内存统计的更新时间超出可表示范围")
			}
			lines = append(lines, fmt.Sprintf("%s: %s", label, time.Unix(int64(number), 0).Format("2006-01-02 15:04:05")))
		default:
			lines = append(lines, label+": "+humanBytes(number*1024))
		}
	}
	return strings.Join(lines, "\n"), nil
}

const maxInt64 = int64(^uint64(0) >> 1)
