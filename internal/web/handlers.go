package web

import (
	"context"
	"crypto/subtle"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"webvirtcloud-go/internal/auth"
	"webvirtcloud-go/internal/cluster"
	"webvirtcloud-go/internal/command"
	"webvirtcloud-go/internal/id"
	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

type auditPageData struct {
	Audits    []store.Audit
	HostNames map[string]string
	Actions   []string
	Actors    []string
	Page      int
	HasNext   bool
	Query     string
	Action    string
	Actor     string
	HostID    string
	VMName    string
	Since     string
	Until     string
	Filtered  bool
	PrevURL   string
	NextURL   string
	ExportURL string
}

// hostPageProbeTimeout bounds a live libvirt read on a page that already has
// another way to show failure. SSH to an unreachable host otherwise holds the
// response until the transport banner timeout, then the command timeout.
const hostPageProbeTimeout = 4 * time.Second

type dashboardData struct {
	Hosts              []store.Host
	HostCount          int
	VMCount            int
	RunningVMCount     int
	UserCount          int
	Tools              []command.Tool
	Jobs               []store.Job
	Audit              []store.Audit
	Stats              store.QueueStats
	Live               []dashboardHostLive
	FullPools          []nearlyFullPool
	UnreachableRunning []unreachableRunningHost
	StaleProbes        []staleProbeHost
}

type dashboardHostLive struct {
	Host    store.Host
	Domains []dashboardVMLive
	Warning string
}

type dashboardVMLive struct {
	HostID          string
	Name            string
	State           string
	CPU             string
	Memory          string
	Disk            string
	Usage           int
	CPUTimeNanos    uint64 `json:"CPUTimeNanos,omitempty"`
	VCPUs           int    `json:"VCPUs,omitempty"`
	BlockReadBytes  uint64 `json:"BlockReadBytes,omitempty"`
	BlockWriteBytes uint64 `json:"BlockWriteBytes,omitempty"`
	NetRxBytes      uint64 `json:"NetRxBytes,omitempty"`
	NetTxBytes      uint64 `json:"NetTxBytes,omitempty"`
}

func (s *Server) dashboard(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFrom(r.Context())
	hosts, err := s.visibleHosts(r)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	stats, err := s.db.QueueStats(r.Context())
	if err != nil {
		s.log.Warn("load dashboard queue stats", "error", err)
	}
	jobs, err := s.db.ListJobs(r.Context(), sess.User.ID, sess.User.Role == "admin", 8)
	if err != nil {
		s.log.Warn("load dashboard jobs", "error", err)
	}
	var audits []store.Audit
	if sess.User.Role == "admin" || sess.User.Role == "operator" {
		audits, err = s.db.RecentAudit(r.Context(), 6)
		if err != nil {
			s.log.Warn("load dashboard audit", "error", err)
		}
	}
	userCount := 0
	if sess.User.Role == "admin" {
		userCount, err = s.db.CountUsers(r.Context())
		if err != nil {
			s.log.Warn("count dashboard users", "error", err)
		}
	}
	vmCount := 0
	runningVMCount := 0
	var live []dashboardHostLive
	var full []nearlyFullPool
	var wg sync.WaitGroup
	wg.Add(3)
	go func() {
		defer wg.Done()
		vmCtx, cancelVMs := context.WithTimeout(r.Context(), hostPageProbeTimeout)
		defer cancelVMs()
		groups := s.filterDesktopGroups(r.WithContext(vmCtx), s.loadVMGroups(vmCtx, hosts))
		vmCount, runningVMCount = dashboardVMCounts(groups)
	}()
	go func() {
		defer wg.Done()
		live = s.dashboardLive(r.Context(), hosts)
		if sess.User.Role == "desktop" {
			live = s.filterDesktopLive(r, live)
		}
	}()
	go func() {
		defer wg.Done()
		full = s.nearlyFullHostPools(r, hosts)
	}()
	wg.Wait()
	healthRows, err := s.db.ListHostHealth(r.Context())
	if err != nil {
		s.log.Warn("load dashboard host health", "error", err)
	}
	s.render(w, r, "dashboard", pageData{
		Title: "概览", Nav: "dashboard",
		Data: dashboardData{
			Hosts: hosts, HostCount: len(hosts), VMCount: vmCount, RunningVMCount: runningVMCount, UserCount: userCount,
			Tools: s.runner.Tools(), Jobs: jobs, Audit: audits, Stats: stats, Live: live, FullPools: full,
			UnreachableRunning: unreachableRunningHosts(hosts, healthRows),
			StaleProbes:        staleProbeHosts(hosts, healthRows, time.Now()),
		},
	})
}

func dashboardVMCounts(groups []vmGroup) (total, running int) {
	for _, group := range groups {
		if group.Err != "" {
			continue
		}
		total += len(group.Domains)
		for _, domain := range group.Domains {
			if domain.State == "running" {
				running++
			}
		}
	}
	return total, running
}

func (s *Server) nearlyFullHostPools(r *http.Request, hosts []store.Host) []nearlyFullPool {
	var out []nearlyFullPool
	for _, host := range hosts {
		if !host.Enabled {
			continue
		}
		// A dead SSH host must not hold the overview while listing pools.
		ctx, cancel := context.WithTimeout(r.Context(), hostPageProbeTimeout)
		pools, err := s.libvirt.ListPools(ctx, host.ID)
		cancel()
		if err != nil {
			continue
		}
		out = append(out, nearlyFullPools(host.ID, host.Name, pools)...)
	}
	return out
}

func dashboardLiveWithAccess(live []dashboardHostLive, access []store.VMAccess) []dashboardHostLive {
	allowed := map[string]map[string]bool{}
	for _, item := range access {
		if allowed[item.HostID] == nil {
			allowed[item.HostID] = map[string]bool{}
		}
		allowed[item.HostID][item.VMName] = true
	}
	filtered := make([]dashboardHostLive, 0, len(live))
	for _, item := range live {
		names := allowed[item.Host.ID]
		domains := make([]dashboardVMLive, 0, len(item.Domains))
		for _, domain := range item.Domains {
			if names[domain.Name] {
				domains = append(domains, domain)
			}
		}
		item.Domains = domains
		filtered = append(filtered, item)
	}
	return filtered
}

func (s *Server) filterDesktopLive(r *http.Request, live []dashboardHostLive) []dashboardHostLive {
	sess, ok := sessionFrom(r.Context())
	if !ok || sess.User.Role != "desktop" {
		return live
	}
	access, err := s.db.ListVMAccess(r.Context(), sess.User.ID)
	if err != nil {
		s.logRequestError(r, "load desktop dashboard access", err)
		return nil
	}
	return dashboardLiveWithAccess(live, access)
}

func (s *Server) dashboardLive(ctx context.Context, hosts []store.Host) []dashboardHostLive {
	out := make([]dashboardHostLive, 0, len(hosts))
	for _, host := range hosts {
		if !host.Enabled {
			continue
		}
		// Live cards are optional. The stored health probe already says when a
		// host is unreachable, so this page stops waiting after a few seconds.
		probeCtx, cancel := context.WithTimeout(ctx, hostPageProbeTimeout)
		stats, err := s.libvirt.DomainStats(probeCtx, host.ID)
		s.evaluateAlerts(probeCtx, host)
		cancel()
		item := dashboardHostLive{Host: host, Domains: dashboardVMViews(host.ID, stats)}
		if err != nil {
			s.log.Warn("load dashboard domain stats", "host", host.Name, "error", err)
			item.Warning = "实时资源读取失败"
		}
		out = append(out, item)
	}
	return out
}

func (s *Server) hostsPage(w http.ResponseWriter, r *http.Request) {
	hosts, err := s.visibleHosts(r)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	redacted := make(map[string]string, len(hosts))
	for _, host := range hosts {
		uri, err := libvirt.DecryptURI(s.cipher, host)
		if err != nil {
			redacted[host.ID] = "[无法解密]"
			continue
		}
		redacted[host.ID] = redactURI(uri)
	}
	s.render(w, r, "hosts", pageData{Title: "主机", Nav: "hosts", Data: map[string]any{"Hosts": hosts, "Redacted": redacted}})
}

func (s *Server) hostNewPage(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, "host_form", pageData{Title: "添加主机", Nav: "hosts", Data: map[string]any{"Host": store.Host{Enabled: true}, "Editing": false}})
}

func (s *Server) hostCreate(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.Form.Get("name"))
	uri := strings.TrimSpace(r.Form.Get("uri"))
	description := strings.TrimSpace(r.Form.Get("description"))
	if err := validateDisplayText(name, 128, "主机名称"); err != nil {
		s.redirectError(w, r, "/hosts/new", "主机名称无效")
		return
	}
	if name == "" {
		s.redirectError(w, r, "/hosts/new", "主机名称不能为空")
		return
	}
	if err := validateDisplayText(description, 2000, "主机描述"); err != nil {
		s.redirectError(w, r, "/hosts/new", "主机描述无效")
		return
	}
	if err := command.ValidateURI(uri); err != nil || uri == "" {
		s.redirectError(w, r, "/hosts/new", "libvirt URI 无效")
		return
	}
	if err := command.CheckSSHFiles(uri); err != nil {
		s.redirectError(w, r, "/hosts/new", err.Error())
		return
	}
	hostID := id.New("host")
	encrypted, err := s.cipher.SealFor("host:"+hostID, uri)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	host := store.Host{
		ID: hostID, Name: name, URICiphertext: encrypted,
		Description: description, Enabled: r.Form.Get("enabled") == "1",
	}
	if err := s.db.CreateHost(r.Context(), host); err != nil {
		if store.IsUniqueViolation(err) {
			s.redirectError(w, r, "/hosts/new", "主机名称已存在")
			return
		}
		s.serverError(w, r, err)
		return
	}
	sess, _ := sessionFrom(r.Context())
	s.audit.Record(r.Context(), store.Audit{ActorID: sess.User.ID, ActorName: sess.User.Username, Action: "host.create", HostID: host.ID, RemoteIP: s.clientIP(r), Detail: map[string]any{"name": name}})
	http.Redirect(w, r, flashURL("/hosts/"+host.ID, "主机已添加", "ok"), http.StatusSeeOther)
}

func (s *Server) hostDetail(w http.ResponseWriter, r *http.Request) {
	host, err := s.db.GetHost(r.Context(), r.PathValue("id"))
	if err != nil {
		s.hostLookupError(w, r, err)
		return
	}
	if err := s.ensureHostVisible(r, host.ID); errors.Is(err, errHostForbidden) {
		s.renderError(w, r, http.StatusForbidden, "权限不足", "当前账号没有该主机的授权。")
		return
	} else if err != nil {
		s.serverError(w, r, err)
		return
	}
	uri, decryptErr := libvirt.DecryptURI(s.cipher, host)
	sess, _ := sessionFrom(r.Context())
	jobs, jobsErr := s.db.ListJobsByHost(r.Context(), sess.User.ID, sess.User.Role == "admin", host.ID, 10)
	if jobsErr != nil {
		s.serverError(w, r, jobsErr)
		return
	}
	redactedURI := redactURI(uri)
	if decryptErr != nil {
		redactedURI = "[无法解密]"
	}
	probeCtx, cancel := context.WithTimeout(r.Context(), hostPageProbeTimeout)
	domains, domainErr := s.libvirt.ListDomains(probeCtx, host.ID)
	cancel()
	if domainErr != nil {
		s.logRequestError(r, "load domains for maintenance impact", domainErr)
	}
	impact := buildMaintenanceImpact(domains, jobs, domainErr != nil)
	preview := buildRebootPreview(domains)
	s.render(w, r, "host_detail", pageData{Title: host.Name, Nav: "hosts", Data: map[string]any{"Host": host, "Redacted": redactedURI, "Jobs": jobs, "Impact": impact, "Reboot": preview}})
}

func (s *Server) hostEditPage(w http.ResponseWriter, r *http.Request) {
	host, err := s.db.GetHost(r.Context(), r.PathValue("id"))
	if err != nil {
		s.hostLookupError(w, r, err)
		return
	}
	s.render(w, r, "host_form", pageData{Title: "编辑主机", Nav: "hosts", Data: map[string]any{"Host": host, "Editing": true}})
}

func (s *Server) hostUpdate(w http.ResponseWriter, r *http.Request) {
	host, err := s.db.GetHost(r.Context(), r.PathValue("id"))
	if err != nil {
		s.hostLookupError(w, r, err)
		return
	}
	name := strings.TrimSpace(r.Form.Get("name"))
	if err := validateDisplayText(name, 128, "主机名称"); err != nil {
		s.redirectError(w, r, "/hosts/"+host.ID+"/edit", "主机名称无效")
		return
	}
	if name == "" {
		s.redirectError(w, r, "/hosts/"+host.ID+"/edit", "主机名称不能为空")
		return
	}
	description := strings.TrimSpace(r.Form.Get("description"))
	if err := validateDisplayText(description, 2000, "主机描述"); err != nil {
		s.redirectError(w, r, "/hosts/"+host.ID+"/edit", "主机描述无效")
		return
	}
	uriChanged := false
	if raw := strings.TrimSpace(r.Form.Get("uri")); raw != "" {
		if err := command.ValidateURI(raw); err != nil {
			s.redirectError(w, r, "/hosts/"+host.ID+"/edit", "libvirt URI 无效")
			return
		}
		if err := command.CheckSSHFiles(raw); err != nil {
			s.redirectError(w, r, "/hosts/"+host.ID+"/edit", err.Error())
			return
		}
		current, decryptErr := libvirt.DecryptURI(s.cipher, host)
		if decryptErr != nil || current != raw {
			encrypted, err := s.cipher.SealFor("host:"+host.ID, raw)
			if err != nil {
				s.serverError(w, r, err)
				return
			}
			host.URICiphertext = encrypted
			uriChanged = true
		}
	}
	host.Name = name
	host.Description = description
	host.Enabled = r.Form.Get("enabled") == "1"
	if err := s.db.UpdateHost(r.Context(), host); err != nil {
		if errors.Is(err, store.ErrHostHasActiveJobs) && uriChanged {
			s.redirectError(w, r, "/hosts/"+host.ID+"/edit", "该主机仍有排队或运行中的任务，修改连接 URI 前请等待任务结束或取消任务")
			return
		}
		if store.IsUniqueViolation(err) {
			s.redirectError(w, r, "/hosts/"+host.ID+"/edit", "主机名称已存在")
			return
		}
		s.serverError(w, r, err)
		return
	}
	sess, _ := sessionFrom(r.Context())
	s.audit.Record(r.Context(), store.Audit{ActorID: sess.User.ID, ActorName: sess.User.Username, Action: "host.update", HostID: host.ID, RemoteIP: s.clientIP(r), Detail: map[string]any{"name": name, "enabled": host.Enabled, "uri_changed": uriChanged}})
	http.Redirect(w, r, flashURL("/hosts/"+host.ID, "主机已更新", "ok"), http.StatusSeeOther)
}

func (s *Server) hostDelete(w http.ResponseWriter, r *http.Request) {
	if r.Form.Get("confirm") != "yes" || r.Form.Get("ack") != "yes" {
		s.redirectError(w, r, "/hosts/"+r.PathValue("id"), "删除主机需要显式确认")
		return
	}
	host, err := s.db.GetHost(r.Context(), r.PathValue("id"))
	if err != nil {
		s.hostLookupError(w, r, err)
		return
	}
	if message := s.hostDeleteBlocked(r, host); message != "" {
		s.redirectError(w, r, "/hosts/"+host.ID, message)
		return
	}
	if err := s.db.DeleteHost(r.Context(), host.ID); err != nil {
		if errors.Is(err, store.ErrHostHasActiveJobs) {
			s.redirectError(w, r, "/hosts/"+host.ID, "该主机仍有排队或运行中的任务，请等待任务结束后再删除")
			return
		}
		s.serverError(w, r, err)
		return
	}
	sess, _ := sessionFrom(r.Context())
	s.audit.Record(r.Context(), store.Audit{ActorID: sess.User.ID, ActorName: sess.User.Username, Action: "host.delete", HostID: host.ID, RemoteIP: s.clientIP(r), Detail: map[string]any{"name": host.Name}})
	http.Redirect(w, r, flashURL("/hosts", "主机配置已删除（不会删除宿主机上的虚拟机）", "ok"), http.StatusSeeOther)
}

// hostDeleteBlocked refuses to drop a connection while libvirt still has
// domains, or while the panel cannot check. Deleting the row would not delete
// those domains, but it would hide them from the panel.
func (s *Server) hostDeleteBlocked(r *http.Request, host store.Host) string {
	if !host.Enabled {
		return "主机已禁用，无法确认上面是否还有虚拟机。请先启用并确认清单为空后再删除"
	}
	ctx, cancel := context.WithTimeout(r.Context(), hostPageProbeTimeout)
	defer cancel()
	domains, err := s.libvirt.ListDomains(ctx, host.ID)
	if err != nil {
		s.logRequestError(r, "count domains before host delete", err)
		return "无法确认这台主机上是否还有虚拟机，已拒绝删除"
	}
	if len(domains) > 0 {
		return fmt.Sprintf("这台主机上还有 %d 台虚拟机。删除连接配置不会删除它们，请先在宿主机上处理后再删除", len(domains))
	}
	return ""
}

func (s *Server) hostTest(w http.ResponseWriter, r *http.Request) {
	host, err := s.db.GetHost(r.Context(), r.PathValue("id"))
	if err != nil {
		s.hostLookupError(w, r, err)
		return
	}
	if !s.hostVisibleOrDeny(w, r, host.ID) {
		return
	}
	sess, _ := sessionFrom(r.Context())
	jobID, err := s.enqueueCommand(r, sess.User, host.ID, "host-test", "测试 libvirt 连接", "virsh", []string{"version"}, "", 30)
	if err != nil {
		s.redirectError(w, r, "/hosts/"+host.ID, err.Error())
		return
	}
	// #nosec G710 -- jobID is generated by the enqueue path and the destination is a local fixed prefix.
	// #nosec G710 -- jobID is generated by the enqueue path and the destination is a local fixed prefix.
	http.Redirect(w, r, "/jobs/"+jobID, http.StatusSeeOther)
}

func (s *Server) hostHealth(w http.ResponseWriter, r *http.Request) {
	host, err := s.db.GetHost(r.Context(), r.PathValue("id"))
	if err != nil {
		s.hostLookupError(w, r, err)
		return
	}
	if !s.hostVisibleOrDeny(w, r, host.ID) {
		return
	}
	hypervisor := strings.TrimSpace(r.Form.Get("hypervisor"))
	if hypervisor == "" {
		hypervisor = "qemu"
	}
	args := []string{"--quiet", hypervisor}
	if _, err := command.JobMinimumRole("host-test", "virt-host-validate", args); err != nil {
		s.redirectError(w, r, "/hosts/"+host.ID, "宿主机健康检查参数无效")
		return
	}
	sess, _ := sessionFrom(r.Context())
	jobID, err := s.enqueueCommand(r, sess.User, host.ID, "host-test", "检查宿主机虚拟化环境", "virt-host-validate", args, "", 60)
	if err != nil {
		s.redirectError(w, r, "/hosts/"+host.ID, err.Error())
		return
	}
	// #nosec G710 -- jobID is generated by the enqueue path and the destination is a local fixed prefix.
	// #nosec G710 -- jobID is generated by the enqueue path and the destination is a local fixed prefix.
	http.Redirect(w, r, "/jobs/"+jobID, http.StatusSeeOther)
}

func (s *Server) hostVMsPage(w http.ResponseWriter, r *http.Request) {
	host, err := s.db.GetHost(r.Context(), r.PathValue("id"))
	if err != nil {
		s.hostLookupError(w, r, err)
		return
	}
	if !s.hostVisibleOrDeny(w, r, host.ID) {
		return
	}
	groups := s.loadVMGroups(r.Context(), []store.Host{host})
	groups = s.filterDesktopGroups(r, groups)
	sparks := s.vmSparklines(r.Context(), []string{host.ID}, time.Now())
	s.render(w, r, "vms", pageData{Title: "虚拟机", Nav: "hosts", Data: map[string]any{"Groups": groups, "Sparklines": sparks, "Idle": idleVMs(groups), "Paused": pausedVMs(groups), "Unbacked": s.unbackedVMs(r, groups), "NoAgent": s.noAgentVMs(r, groups), "NoAddress": s.noAddressVMs(r, groups), "NoCurrent": s.noCurrentSnapshots(r, groups), "BootMenu": s.bootMenus(r, groups), "EmptyCDROM": s.emptyCDROMs(r, groups), "NoMemory": s.unreportedMemory(r, groups), "NoWatchdog": s.noWatchdogs(r, groups), "NoNUMA": s.unboundNUMAs(r, groups), "NoRNG": s.noRNGs(r, groups), "CrashNoRestart": s.crashNoRestarts(r, groups), "NoPanic": s.noPanics(r, groups), "PoweroffNoRestart": s.poweroffNoRestarts(r, groups), "RebootNoRestart": s.rebootNoRestarts(r, groups), "LockNoRestart": s.lockNoRestarts(r, groups), "Exposed": s.exposedConsoles(r, groups)}})
}

func (s *Server) allVMsPage(w http.ResponseWriter, r *http.Request) {
	hosts, err := s.visibleHosts(r)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	groups := s.loadVMGroups(r.Context(), hosts)
	groups = s.filterDesktopGroups(r, groups)
	groups = filterVMGroups(groups, query)
	hostIDs := make([]string, 0, len(groups))
	for _, group := range groups {
		hostIDs = append(hostIDs, group.Host.ID)
	}
	sparks := s.vmSparklines(r.Context(), hostIDs, time.Now())
	s.render(w, r, "vms", pageData{Title: "虚拟机", Nav: "vms", Data: map[string]any{"Groups": groups, "Query": query, "Sparklines": sparks, "Suggestion": s.createPlacement(r), "Idle": idleVMs(groups), "Paused": pausedVMs(groups), "Unbacked": s.unbackedVMs(r, groups), "NoAgent": s.noAgentVMs(r, groups), "NoAddress": s.noAddressVMs(r, groups), "NoCurrent": s.noCurrentSnapshots(r, groups), "BootMenu": s.bootMenus(r, groups), "EmptyCDROM": s.emptyCDROMs(r, groups), "NoMemory": s.unreportedMemory(r, groups), "NoWatchdog": s.noWatchdogs(r, groups), "NoNUMA": s.unboundNUMAs(r, groups), "NoRNG": s.noRNGs(r, groups), "CrashNoRestart": s.crashNoRestarts(r, groups), "NoPanic": s.noPanics(r, groups), "PoweroffNoRestart": s.poweroffNoRestarts(r, groups), "RebootNoRestart": s.rebootNoRestarts(r, groups), "LockNoRestart": s.lockNoRestarts(r, groups), "Exposed": s.exposedConsoles(r, groups), "DeepSnapshots": s.deepSnapshots(r, groups)}})
}

// filterVMGroups keeps domains whose name contains the query. A host with no
// match is omitted, but a host whose inventory could not be read stays so the
// failure is not hidden by the search. A blank query returns the groups unchanged.
func filterVMGroups(groups []vmGroup, query string) []vmGroup {
	query = strings.TrimSpace(query)
	if query == "" {
		return groups
	}
	needle := strings.ToLower(query)
	filtered := make([]vmGroup, 0, len(groups))
	for _, group := range groups {
		if group.Err != "" {
			filtered = append(filtered, group)
			continue
		}
		domains := make([]libvirt.Domain, 0, len(group.Domains))
		for _, domain := range group.Domains {
			if strings.Contains(strings.ToLower(domain.Name), needle) {
				domains = append(domains, domain)
			}
		}
		if len(domains) == 0 {
			continue
		}
		group.Domains = domains
		filtered = append(filtered, group)
	}
	return filtered
}

func (s *Server) exposedConsoles(r *http.Request, groups []vmGroup) map[string]bool {
	out := map[string]bool{}
	for _, group := range groups {
		if group.Err != "" {
			continue
		}
		for _, domain := range group.Domains {
			if domain.State != "running" {
				continue
			}
			xmlText, err := s.libvirt.DomainXML(r.Context(), group.Host.ID, domain.Name)
			if err != nil {
				continue
			}
			if consoleExposed(domain.State, libvirt.ParseGraphics(xmlText)) {
				out[group.Host.ID+"/"+domain.Name] = true
			}
		}
	}
	return out
}

func (s *Server) disksOutsideCheckpoints(r *http.Request, hostID, vmName string, detail libvirt.DomainDetail) []unbackedDisk {
	var xmls []string
	for _, backup := range detail.Backups {
		res, err := s.libvirt.RunReadOnly(r.Context(), hostID, []string{"checkpoint-dumpxml", vmName, backup.Name}, 10*time.Second)
		if err != nil {
			continue
		}
		xmls = append(xmls, res.Stdout)
	}
	return disksOutsideCheckpoints(detail.BlockList, xmls)
}

func (s *Server) deepSnapshots(r *http.Request, groups []vmGroup) []deepSnapshot {
	var out []deepSnapshot
	for _, group := range groups {
		if group.Err != "" {
			continue
		}
		snapshots := map[string][]libvirt.Snapshot{}
		for _, domain := range group.Domains {
			items, err := s.libvirt.ListSnapshots(r.Context(), group.Host.ID, domain.Name)
			if err != nil {
				continue
			}
			snapshots[domain.Name] = items
		}
		out = append(out, deepSnapshotChains(group.Host.ID, group.Host.Name, group.Domains, snapshots)...)
	}
	return out
}

func (s *Server) unboundNUMAs(r *http.Request, groups []vmGroup) map[string]bool {
	out := map[string]bool{}
	for _, group := range groups {
		if group.Err != "" {
			continue
		}
		capabilities, err := s.libvirt.Capabilities(r.Context(), group.Host.ID)
		if err != nil || numaCellCount(capabilities) < 2 {
			continue
		}
		for _, domain := range group.Domains {
			if domain.State != "running" {
				continue
			}
			xmlText, err := s.libvirt.DomainXML(r.Context(), group.Host.ID, domain.Name)
			if err != nil {
				continue
			}
			if unboundNUMA(domain.State, xmlText, capabilities) {
				out[group.Host.ID+"/"+domain.Name] = true
			}
		}
	}
	return out
}

func (s *Server) crashNoRestarts(r *http.Request, groups []vmGroup) map[string]bool {
	out := map[string]bool{}
	for _, group := range groups {
		if group.Err != "" {
			continue
		}
		for _, domain := range group.Domains {
			xmlText, err := s.libvirt.DomainXML(r.Context(), group.Host.ID, domain.Name)
			if err != nil || xmlText == "" {
				continue
			}
			if crashWillNotRestart(xmlText) {
				out[group.Host.ID+"/"+domain.Name] = true
			}
		}
	}
	return out
}

func (s *Server) poweroffNoRestarts(r *http.Request, groups []vmGroup) map[string]bool {
	out := map[string]bool{}
	for _, group := range groups {
		if group.Err != "" {
			continue
		}
		for _, domain := range group.Domains {
			xmlText, err := s.libvirt.DomainXML(r.Context(), group.Host.ID, domain.Name)
			if err != nil || xmlText == "" {
				continue
			}
			if poweroffWillNotRestart(xmlText) {
				out[group.Host.ID+"/"+domain.Name] = true
			}
		}
	}
	return out
}

func (s *Server) rebootNoRestarts(r *http.Request, groups []vmGroup) map[string]bool {
	out := map[string]bool{}
	for _, group := range groups {
		if group.Err != "" {
			continue
		}
		for _, domain := range group.Domains {
			xmlText, err := s.libvirt.DomainXML(r.Context(), group.Host.ID, domain.Name)
			if err != nil || xmlText == "" {
				continue
			}
			if rebootWillNotRestart(xmlText) {
				out[group.Host.ID+"/"+domain.Name] = true
			}
		}
	}
	return out
}

func (s *Server) lockNoRestarts(r *http.Request, groups []vmGroup) map[string]bool {
	out := map[string]bool{}
	for _, group := range groups {
		if group.Err != "" {
			continue
		}
		for _, domain := range group.Domains {
			xmlText, err := s.libvirt.DomainXML(r.Context(), group.Host.ID, domain.Name)
			if err != nil || xmlText == "" {
				continue
			}
			if lockWillNotRestart(xmlText) {
				out[group.Host.ID+"/"+domain.Name] = true
			}
		}
	}
	return out
}

func (s *Server) noPanics(r *http.Request, groups []vmGroup) map[string]bool {
	out := map[string]bool{}
	for _, group := range groups {
		if group.Err != "" {
			continue
		}
		for _, domain := range group.Domains {
			xmlText, err := s.libvirt.DomainXML(r.Context(), group.Host.ID, domain.Name)
			if err != nil || xmlText == "" {
				continue
			}
			if noPanic(xmlText) {
				out[group.Host.ID+"/"+domain.Name] = true
			}
		}
	}
	return out
}

func (s *Server) noRNGs(r *http.Request, groups []vmGroup) map[string]bool {
	out := map[string]bool{}
	for _, group := range groups {
		if group.Err != "" {
			continue
		}
		for _, domain := range group.Domains {
			xmlText, err := s.libvirt.DomainXML(r.Context(), group.Host.ID, domain.Name)
			if err != nil || xmlText == "" {
				continue
			}
			if noRNG(xmlText) {
				out[group.Host.ID+"/"+domain.Name] = true
			}
		}
	}
	return out
}

func (s *Server) noWatchdogs(r *http.Request, groups []vmGroup) map[string]bool {
	out := map[string]bool{}
	for _, group := range groups {
		if group.Err != "" {
			continue
		}
		for _, domain := range group.Domains {
			if domain.State != "running" {
				continue
			}
			xmlText, err := s.libvirt.DomainXML(r.Context(), group.Host.ID, domain.Name)
			if err != nil {
				continue
			}
			if noWatchdog(domain.State, xmlText) {
				out[group.Host.ID+"/"+domain.Name] = true
			}
		}
	}
	return out
}

func (s *Server) unreportedMemory(r *http.Request, groups []vmGroup) map[string]bool {
	out := map[string]bool{}
	for _, group := range groups {
		if group.Err != "" {
			continue
		}
		stats, err := s.libvirt.DomainStats(r.Context(), group.Host.ID)
		if err != nil {
			continue
		}
		for name := range unreportedMemory(group.Domains, stats) {
			out[group.Host.ID+"/"+name] = true
		}
	}
	return out
}

func (s *Server) emptyCDROMs(r *http.Request, groups []vmGroup) map[string]bool {
	out := map[string]bool{}
	for _, group := range groups {
		if group.Err != "" {
			continue
		}
		for _, domain := range group.Domains {
			output, err := s.libvirt.BlockDevices(r.Context(), group.Host.ID, domain.Name)
			if err != nil {
				continue
			}
			if emptyCDROM(libvirt.ParseBlockDevices(output)) {
				out[group.Host.ID+"/"+domain.Name] = true
			}
		}
	}
	return out
}

func (s *Server) bootMenus(r *http.Request, groups []vmGroup) map[string]bool {
	return bootMenuOpen(groups, func(hostID, name string) (string, error) {
		return s.libvirt.DomainXML(r.Context(), hostID, name)
	})
}

func (s *Server) noCurrentSnapshots(r *http.Request, groups []vmGroup) map[string]bool {
	out := map[string]bool{}
	for _, group := range groups {
		if group.Err != "" {
			continue
		}
		for _, domain := range group.Domains {
			snapshots, err := s.libvirt.ListSnapshots(r.Context(), group.Host.ID, domain.Name)
			if noCurrentSnapshot(snapshots, err) {
				out[group.Host.ID+"/"+domain.Name] = true
			}
		}
	}
	return out
}

func (s *Server) noAddressVMs(r *http.Request, groups []vmGroup) map[string]bool {
	return noAddressFromProbe(groups, func(hostID, name string) bool {
		_, err := s.libvirt.GuestAgentInfo(r.Context(), hostID, name)
		return err == nil
	}, func(hostID, name string) bool {
		addresses, err := s.libvirt.GuestAddresses(r.Context(), hostID, name)
		return err == nil && len(addresses) > 0
	})
}

func (s *Server) noAgentVMs(r *http.Request, groups []vmGroup) map[string]bool {
	return noAgentFromProbe(groups, func(hostID, name string) bool {
		_, err := s.libvirt.GuestAgentInfo(r.Context(), hostID, name)
		return err != nil
	})
}

func noAgentFromProbe(groups []vmGroup, missing func(hostID, name string) bool) map[string]bool {
	out := map[string]bool{}
	for _, group := range groups {
		if group.Err != "" {
			continue
		}
		for _, domain := range group.Domains {
			if domain.State != "running" {
				continue
			}
			if missing(group.Host.ID, domain.Name) {
				out[group.Host.ID+"/"+domain.Name] = true
			}
		}
	}
	return out
}

func (s *Server) unbackedVMs(r *http.Request, groups []vmGroup) map[string]bool {
	out := map[string]bool{}
	for _, group := range groups {
		if group.Err != "" {
			continue
		}
		for _, domain := range group.Domains {
			backups, err := s.libvirt.ListBackups(r.Context(), group.Host.ID, domain.Name)
			if err != nil {
				continue
			}
			if backupFreshness(backups, time.Now()).Status == "none" {
				out[group.Host.ID+"/"+domain.Name] = true
			}
		}
	}
	return out
}

func (s *Server) filterDesktopGroups(r *http.Request, groups []vmGroup) []vmGroup {
	sess, ok := sessionFrom(r.Context())
	if !ok || sess.User.Role != "desktop" {
		return groups
	}
	access, err := s.db.ListVMAccess(r.Context(), sess.User.ID)
	if err != nil {
		s.logRequestError(r, "load desktop VM access", err)
		return nil
	}
	allowed := make(map[string]map[string]bool)
	for _, item := range access {
		if allowed[item.HostID] == nil {
			allowed[item.HostID] = map[string]bool{}
		}
		allowed[item.HostID][item.VMName] = true
	}
	filtered := make([]vmGroup, 0, len(groups))
	for _, group := range groups {
		names := allowed[group.Host.ID]
		if len(names) == 0 {
			continue
		}
		domains := make([]libvirt.Domain, 0, len(group.Domains))
		for _, domain := range group.Domains {
			if names[domain.Name] {
				domains = append(domains, domain)
			}
		}
		group.Domains = domains
		filtered = append(filtered, group)
	}
	return filtered
}

type vmGroup struct {
	Host    store.Host
	Domains []libvirt.Domain
	Err     string
	cause   error
}

func (s *Server) loadVMGroups(ctx context.Context, hosts []store.Host) []vmGroup {
	groups := loadVMGroups(ctx, hosts, 8, s.libvirt.ListDomains)
	for _, group := range groups {
		if group.cause != nil {
			s.log.Warn("load host VMs", "host_id", group.Host.ID, "host", group.Host.Name, "error", group.cause)
		}
	}
	return groups
}

type listDomainsFunc func(context.Context, string) ([]libvirt.Domain, error)

func loadVMGroups(ctx context.Context, hosts []store.Host, limit int, listDomains listDomainsFunc) []vmGroup {
	if limit < 1 {
		limit = 1
	}
	groups := make([]vmGroup, len(hosts))
	var wg sync.WaitGroup
	sem := make(chan struct{}, limit)
	for i, host := range hosts {
		groups[i].Host = host
		if !host.Enabled {
			groups[i].Err = "主机已禁用"
			continue
		}
		if err := ctx.Err(); err != nil {
			groups[i].Err = "请求已取消"
			continue
		}
		select {
		case sem <- struct{}{}:
		case <-ctx.Done():
			groups[i].Err = "请求已取消"
			continue
		}
		wg.Add(1)
		go func(idx int, h store.Host) {
			defer wg.Done()
			defer func() { <-sem }()
			defer func() {
				if recovered := recover(); recovered != nil {
					groups[idx].Domains = nil
					groups[idx].Err = "读取虚拟机清单时发生内部错误"
				}
			}()
			runCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
			defer cancel()
			domains, err := listDomains(runCtx, h.ID)
			if err != nil {
				groups[idx].Err = "无法读取虚拟机清单，请检查主机连接或查看服务日志"
				groups[idx].cause = err
				return
			}
			for j := range domains {
				domains[j].HostID = h.ID
				domains[j].HostName = h.Name
			}
			groups[idx].Domains = domains
		}(i, host)
	}
	wg.Wait()
	return groups
}

type kvRow struct{ Key, Value string }

type vmActionView struct {
	Name, Label, Confirm            string
	Destructive, AdminOnly, Primary bool
}

type networkChoice struct {
	Name     string
	Inactive bool
}

func (s *Server) vmPage(w http.ResponseWriter, r *http.Request) {
	host, err := s.db.GetHost(r.Context(), r.PathValue("id"))
	if err != nil {
		s.hostLookupError(w, r, err)
		return
	}
	vmName := r.PathValue("vm")
	if err := libvirt.ValidateName(vmName); err != nil {
		s.renderError(w, r, http.StatusBadRequest, "名称无效", err.Error())
		return
	}
	if !s.hostVisibleOrDeny(w, r, host.ID) {
		return
	}
	sess, _ := sessionFrom(r.Context())
	detail, err := s.libvirt.Detail(r.Context(), host.ID, vmName, true)
	if err != nil {
		if errors.Is(err, libvirt.ErrDomainNotFound) {
			s.renderError(w, r, http.StatusNotFound, "虚拟机不存在", "这台主机上没有名为“"+vmName+"”的虚拟机。请回到虚拟机列表核对名称。")
			return
		}
		if hostDisabled(err) {
			s.renderHostDisabled(w, r)
			return
		}
		s.logRequestError(r, "load VM detail", err)
		s.renderError(w, r, http.StatusBadGateway, "无法读取虚拟机", "无法从目标主机读取虚拟机信息，请检查主机连接或查看服务日志。")
		return
	}
	attachSnapshotMarkDigests(detail.Snapshots)
	networks, netErr := s.libvirt.ListNetworks(r.Context(), host.ID)
	if netErr != nil {
		s.logRequestError(r, "list networks for NIC attach", netErr)
	}
	networkChoices := make([]networkChoice, 0, len(networks))
	for _, network := range networks {
		if network.Name == "" {
			continue
		}
		networkChoices = append(networkChoices, networkChoice{
			Name: network.Name, Inactive: network.State != "active" && network.State != "running",
		})
	}
	graphicsXML := detail.XML
	if secureXML, secureErr := s.libvirt.DomainXMLSecure(r.Context(), host.ID, vmName); secureErr != nil {
		s.logRequestError(r, "read graphics password presence", secureErr)
	} else {
		// The secure definition is used only to decide whether a password is set.
		// It is not stored on the page, so the password value is not rendered.
		graphicsXML = secureXML
	}
	var consoleWarnings []string
	if consoleAvailable(detail.Domain.State) {
		if con, consoleErr := s.libvirt.Console(r.Context(), host.ID, vmName); consoleErr == nil {
			consoleWarnings = consoleSecurityWarnings(con)
		}
	}
	infoRows := make([]kvRow, 0, len(detail.Info))
	for key, value := range detail.Info {
		infoRows = append(infoRows, kvRow{Key: key, Value: readableInfoValue(key, value)})
	}
	sort.Slice(infoRows, func(i, j int) bool { return infoRows[i].Key < infoRows[j].Key })
	actions := vmActions(sess.User.Role, detail.Domain.State, detail.Info["Autostart"])
	consoleAllowed, accessErr := s.canUseConsole(r, host.ID, vmName)
	if sess.User.Role == "desktop" && !consoleAllowed && accessErr == nil {
		s.renderError(w, r, http.StatusForbidden, "无权查看虚拟机", "当前账号没有该虚拟机的桌面授权。")
		return
	}
	if accessErr != nil {
		s.serverError(w, r, accessErr)
		return
	}
	stats, _ := s.libvirt.DomainStats(r.Context(), host.ID)
	balloon := balloonView{}
	for _, item := range stats {
		if item.Name == vmName {
			balloon = balloonFromStats(item)
		}
	}
	hostDevices, assignedDevices, hostdevErr := s.libvirt.ListHostDevices(r.Context(), host.ID)
	var vmDevices []libvirt.AssignedDevice
	for _, device := range assignedDevices {
		if device.VM == vmName {
			vmDevices = append(vmDevices, device)
		}
	}
	vmTags, tagErr := s.db.ListVMTags(r.Context(), host.ID)
	if tagErr != nil {
		s.logRequestError(r, "load vm protection", tagErr)
		vmTags = map[string][]string{}
	}
	topology := hostTopology{}
	capabilitiesXML := ""
	if capabilities, capErr := s.libvirt.Capabilities(r.Context(), host.ID); capErr == nil {
		capabilitiesXML = capabilities
		topology = parseHostTopology(capabilities)
	}
	schedules, schedErr := s.db.ListVMSchedules(r.Context(), host.ID, vmName)
	if schedErr != nil {
		s.logRequestError(r, "load vm schedules", schedErr)
	}
	drills, drillErr := s.db.ListBackupDrills(r.Context(), host.ID, vmName)
	if drillErr != nil {
		s.logRequestError(r, "load backup drills", drillErr)
	}
	backupPolicy, policyErr := s.db.BackupPolicyForVM(r.Context(), host.ID, vmName)
	if policyErr != nil && !errors.Is(policyErr, pgx.ErrNoRows) {
		s.logRequestError(r, "load backup policy", policyErr)
		backupPolicy = store.BackupPolicy{}
	}
	maxVCPUs, maxVCPUErr := s.libvirt.MaxVCPUs(r.Context(), host.ID, vmName)
	if maxVCPUErr != nil || maxVCPUs <= 0 {
		maxVCPUs, _ = strconv.Atoi(detail.Info["CPU(s)"])
	}
	page := pageData{Title: vmName, Nav: "vms", Data: map[string]any{
		"Drills": drills, "Schedules": schedules, "BackupPolicy": backupPolicy,
		"Host": host, "VM": vmName, "Detail": detail, "WriteThrough": writeThroughDisks(detail.XML), "DefaultCache": defaultCacheDisks(detail.XML), "MissingDiskCaches": disksWithInvalidCache(detail.XML), "UntunedDisks": untunedDisks(detail.XML), "DiscardOff": discardOffDisks(detail.XML), "MissingDiskDiscards": disksWithInvalidDiscard(detail.XML), "ShareableDisks": shareableDisks(detail.XML), "ReadonlyDisks": readonlyDisks(detail.XML), "MissingDiskReadonly": disksWithoutReadonly(detail.XML), "NoIOThread": noDedicatedIOThread(detail.XML), "NoNUMA": unboundNUMA(detail.Domain.State, detail.XML, capabilitiesXML), "DiskBus": diskBusMismatches(detail.XML), "EmulatedNICs": emulatedNICs(detail.XML), "UnsetMTUNICs": unsetMTUNICs(detail.XML), "BlankHostMTUNICs": nicsWithoutHostMTU(detail.XML), "MissingBandwidthNICs": nicsWithoutBandwidthAverage(detail.XML), "UntrustedGuestRxNICs": nicsWithoutTrustedGuestRx(detail.XML), "BlankTxModeNICs": nicsWithoutTxMode(detail.XML), "OpenIOEventFDNICs": virtioNICsWithoutIOEventFDOff(detail.XML), "EnabledBootROMNICs": nicsWithoutROMDisabled(detail.XML), "SingleQueueNICs": singleQueueVirtioNICs(detail.XML), "OpenOffloadNICs": virtioNICsWithOpenOffload(detail.XML), "BlankLinkNICs": virtioNICsWithoutLinkUp(detail.XML), "LinkDownNICs": nicsWithLinkDown(detail.XML), "MissingNICLinkState": nicsWithoutLinkState(detail.XML), "UserBackendNICs": virtioNICsWithoutVhost(detail.XML), "OpenEventIdxNICs": virtioNICsWithoutEventIdxOff(detail.XML), "DefaultHostNotifyNICs": virtioNICsWithoutHostNotify(detail.XML), "SplitRingNICs": virtioNICsWithoutPackedOn(detail.XML), "UnnumberedIOThreadNICs": virtioNICsWithoutIOThread(detail.XML), "SharedPageNICs": virtioNICsWithoutPagePerVQ(detail.XML), "DefaultDepthNICs": virtioNICsWithoutQueueSize(detail.XML), "DefaultRXDepthNICs": virtioNICsWithoutRXQueueSize(detail.XML), "DefaultTXDepthNICs": virtioNICsWithoutTXQueueSize(detail.XML), "UntranslatedNICs": virtioNICsWithoutIOMMU(detail.XML), "ATSOffNICs": virtioNICsWithoutATS(detail.XML), "RSSOffNICs": virtioNICsWithoutRSS(detail.XML), "OpenMergedRxNICs": virtioNICsWithoutMergedRxOff(detail.XML), "HashReportOffNICs": virtioNICsWithoutHashReport(detail.XML), "MigrationCheck": s.migrationPrecheck(r, host.ID, detail.BlockList), "BackupChainReady": backupChainReady(detail.Backups), "BackupReport": buildBackupReport(detail.Backups, drills, backupPolicy), "InfoRows": infoRows, "Actions": actions, "Balloon": balloon,
		"ConsoleWarnings": consoleWarnings, "ConsoleAllowed": consoleAllowed, "SPICEOnly": spiceOnly(detail.XML),
		"ScreenshotAllowed": consoleAllowed && consoleAvailable(detail.Domain.State),
		"RemovableTargets":  removableDiskTargets(detail.BlockList),
		"MaxMemoryBytes":    parseKiBInfo(detail.Info["Max memory"]), "MaxVCPUs": maxVCPUs,
		"HostDevices": hostDevices, "AssignedDevices": vmDevices, "HostDeviceError": hostdevErr != nil, "Networks": networkChoices, "NetworkError": netErr != nil, "NICChoices": parseNICChoices(detail.Ifaces), "GuestDevices": parseGuestDevices(detail.XML), "WatchdogLabel": watchdogLabel(parseGuestDevices(detail.XML).Watchdog), "BlankWatchdogAction": watchdogsWithoutAction(detail.XML), "MissingWatchdogAction": watchdogsWithoutKnownAction(detail.XML), "MissingWatchdogActionDelay": watchdogsWithoutActionDelay(detail.XML), "MissingWatchdogModel": watchdogsWithoutModel(detail.XML), "MissingWatchdogBus": watchdogsWithoutBus(detail.XML), "MissingWatchdogAliases": watchdogsWithoutAlias(detail.XML), "MissingWatchdogACPIIndexes": watchdogsWithoutACPIIndex(detail.XML), "MissingWatchdogACPINodeSets": watchdogsWithoutACPINodeSet(detail.XML), "MissingWatchdogAddressDetails": watchdogsWithMissingAddressDetail(detail.XML), "MissingWatchdogAddresses": watchdogsWithoutAddress(detail.XML), "BlankRNGBackend": rngsWithoutBackendModel(detail.XML), "MissingRNGModel": rngsWithoutModel(detail.XML), "MissingRNGAddresses": rngsWithoutAddress(detail.XML), "MissingCryptoModel": cryptosWithoutModel(detail.XML), "MissingCryptoAddresses": cryptosWithoutAddress(detail.XML), "MissingRNGDriverIOMMUs": rngsWithoutDriverIOMMU(detail.XML), "MissingRNGDriverATSs": rngsWithoutDriverATS(detail.XML), "MissingRNGDriverPackeds": rngsWithoutDriverPacked(detail.XML), "MissingRNGPagePerVQs": rngsWithoutPagePerVQ(detail.XML), "MissingRNGAliases": rngsWithoutAlias(detail.XML), "MissingRNGACPIIndexes": rngsWithoutACPIIndex(detail.XML), "MissingRNGACPINodeSets": rngsWithoutACPINodeSet(detail.XML), "MissingCryptoDriverIOMMUs": cryptosWithoutDriverIOMMU(detail.XML), "MissingCryptoDriverATSs": cryptosWithoutDriverATS(detail.XML), "MissingCryptoDriverPackeds": cryptosWithoutDriverPacked(detail.XML), "MissingCryptoPagePerVQs": cryptosWithoutPagePerVQ(detail.XML), "MissingCryptoAliases": cryptosWithoutAlias(detail.XML), "MissingCryptoBackendModels": cryptosWithoutBackendModel(detail.XML), "MissingCryptoBackendQueues": cryptosWithoutBackendQueues(detail.XML), "MissingCryptoAddressDetails": cryptosWithMissingAddressDetail(detail.XML), "MissingSmartcardMode": smartcardsWithoutMode(detail.XML), "MissingSmartcardAddresses": smartcardsWithoutAddress(detail.XML), "MissingSmartcardAliases": smartcardsWithoutAlias(detail.XML), "MissingSmartcardACPIIndexes": smartcardsWithoutACPIIndex(detail.XML), "MissingSmartcardACPINodeSets": smartcardsWithoutACPINodeSet(detail.XML), "MissingRNGRate": rngsWithoutRate(detail.XML), "MissingRNGRateBytes": rngsWithoutRateBytes(detail.XML), "MissingRNGRatePeriod": rngsWithoutRatePeriod(detail.XML), "MissingTPMModel": tpmsWithoutModel(detail.XML), "MissingTPMBackend": tpmsWithoutBackend(detail.XML), "MissingTPMVersion": tpmsWithoutVersion(detail.XML), "MissingTPMPersistentStates": tpmsWithoutPersistentState(detail.XML), "MissingTPMDebugLevels": tpmsWithoutDebugLevel(detail.XML), "MissingTPMProfileSources": tpmsWithoutProfileSource(detail.XML), "MissingTPMProfileNames": tpmsWithoutProfileName(detail.XML), "MissingTPMProfileRemoveDisabled": tpmsWithoutProfileRemoveDisabled(detail.XML), "MissingTPMPCRBanks": tpmsWithoutPCRBanks(detail.XML), "MissingTPMStateSources": tpmsWithoutStateSource(detail.XML), "MissingTPMPassthroughDevices": tpmsWithoutPassthroughDevice(detail.XML), "MissingTPMExternalSockets": tpmsWithoutExternalSocket(detail.XML), "MissingTPMEncryptionSecrets": tpmsWithoutEncryptionSecret(detail.XML), "MissingTPMAddresses": tpmsWithoutAddress(detail.XML), "MissingTPMAliases": tpmsWithoutAlias(detail.XML), "MissingTPMAddressDetails": tpmsWithMissingAddressDetail(detail.XML), "MissingMemoryDeviceModel": memoryDevicesWithoutModel(detail.XML), "MissingMemoryDeviceSizes": memoryDevicesWithoutSize(detail.XML), "MissingMemoryDeviceSizeUnit": memoryDevicesWithoutSizeUnit(detail.XML), "MissingMemoryTargetNodes": memoryDevicesWithoutTargetNode(detail.XML), "MissingMemoryDeviceAddresses": memoryDevicesWithoutAddress(detail.XML), "MissingMemoryDeviceDiscards": memoryDevicesWithoutDiscard(detail.XML), "MissingMemoryDeviceBlocks": memoryDevicesWithoutBlock(detail.XML), "MissingMemoryDeviceRequests": memoryDevicesWithoutRequested(detail.XML), "MissingMemoryDeviceCurrents": memoryDevicesWithoutCurrent(detail.XML), "MissingMemoryDeviceDynamicSlots": memoryDevicesWithoutDynamicSlots(detail.XML), "MissingMemoryDeviceAccesses": memoryDevicesWithoutAccess(detail.XML), "MissingMemoryDeviceUUIDs": memoryDevicesWithoutUUID(detail.XML), "MissingMemoryDeviceSourcePageSizes": memoryDevicesWithoutSourcePageSize(detail.XML), "MissingMemoryDeviceSourceNodes": memoryDevicesWithoutSourceNode(detail.XML), "MissingMemoryDeviceSourceNodeFormats": memoryDevicesWithoutSourceNodeFormat(detail.XML), "MissingMemoryDeviceLabelSizes": memoryDevicesWithoutLabelSize(detail.XML), "MissingMemoryDeviceAliases": memoryDevicesWithoutAlias(detail.XML), "MissingMemoryDeviceACPIIndexes": memoryDevicesWithoutACPIIndex(detail.XML), "MissingMemoryDeviceACPINodeSets": memoryDevicesWithoutACPINodeSet(detail.XML), "MissingMemoryDeviceDriverPackeds": memoryDevicesWithoutDriverPacked(detail.XML), "MissingMemoryDeviceAlignSizes": memoryDevicesWithoutAlignSize(detail.XML), "MissingMemoryDeviceAlignUnits": memoryDevicesWithoutAlignUnit(detail.XML), "MissingMemoryDevicePageSizeUnits": memoryDevicesWithoutPageSizeUnit(detail.XML), "MissingMemoryDeviceSourcePaths": memoryDevicesWithoutSourcePath(detail.XML), "MissingMemoryDeviceReadOnly": memoryDevicesWithoutReadOnly(detail.XML), "MissingMemoryDeviceTargetAddresses": memoryDevicesWithoutTargetAddress(detail.XML), "MissingMemoryDeviceDriverIOMMUs": memoryDevicesWithoutDriverIOMMU(detail.XML), "MissingMemoryDeviceDriverATSs": memoryDevicesWithoutDriverATS(detail.XML), "MissingMemoryDevicePagePerVQs": memoryDevicesWithoutPagePerVQ(detail.XML), "MissingMemoryDevicePMEMs": memoryDevicesWithoutPMEM(detail.XML), "Graphics": libvirt.ParseGraphicsPresence(graphicsXML), "OpenConsoles": consolesWithoutPassword(libvirt.ParseGraphicsPresence(graphicsXML)), "DiskControllers": parseDiskControllers(detail.XML), "IDEControllers": ideDiskControllers(detail.XML), "LegacyUSB": legacyUSBControllers(detail.XML), "MissingIOMMU": missingIOMMU(detail.XML), "MissingIOMMUModel": iommusWithoutModel(detail.XML), "MissingIOMMUAliases": iommusWithoutAlias(detail.XML), "MissingIOMMUPciBus": iommusWithoutPciBus(detail.XML), "MissingIOMMUAccel": iommusWithoutAccel(detail.XML), "MissingIOMMUGranule": iommusWithoutGranule(detail.XML), "MissingPstoreSizeUnit": pstoresWithoutSizeUnit(detail.XML), "MissingPstoreBackend": pstoresWithoutBackend(detail.XML), "MissingPstorePath": pstoresWithoutPath(detail.XML), "MissingPstoreAlias": pstoresWithoutAlias(detail.XML), "MissingPstoreAddress": pstoresWithoutAddress(detail.XML), "MissingPstoreAddressDetail": pstoresWithMissingAddressDetail(detail.XML), "MissingSCSIControllerModel": scsiControllersWithoutModel(detail.XML), "MissingUSBControllerModel": usbControllersWithoutModel(detail.XML), "MissingControllerType": controllersWithoutType(detail.XML), "MissingControllerIndex": controllersWithoutIndex(detail.XML), "MissingControllerAddresses": controllersWithoutAddress(detail.XML), "MissingControllerAddressDetails": controllersWithMissingAddressDetail(detail.XML), "MissingControllerACPIIndexes": controllersWithoutACPIIndex(detail.XML), "MissingControllerACPINodeSets": controllersWithoutACPINodeSet(detail.XML), "MissingControllerModels": controllersWithoutModel(detail.XML), "MissingControllerPCIHoles": controllersWithoutPCIHole(detail.XML), "MissingControllerChassisNr": controllersWithoutChassisNr(detail.XML), "MissingControllerChassis": controllersWithoutChassis(detail.XML), "MissingControllerBusNr": controllersWithoutBusNr(detail.XML), "MissingControllerPort": controllersWithoutPort(detail.XML), "MissingControllerHotplug": controllersWithoutHotplug(detail.XML), "MissingControllerNode": controllersWithoutNode(detail.XML), "MissingControllerMemReserve": controllersWithoutMemReserve(detail.XML), "MissingControllerTargetIndex": controllersWithoutTargetIndex(detail.XML), "MissingControllerSpeed": controllersWithoutSpeed(detail.XML), "MissingControllerWidth": controllersWithoutWidth(detail.XML), "MissingControllerDrivers": controllersWithoutDriver(detail.XML), "MissingControllerAliases": controllersWithoutAlias(detail.XML), "MissingControllerQueues": controllersWithoutQueues(detail.XML), "MissingControllerCommandsPerLUN": controllersWithoutCommandsPerLUN(detail.XML), "MissingControllerMaxSectors": controllersWithoutMaxSectors(detail.XML), "MissingControllerDriverIOMMUs": controllersWithoutDriverIOMMU(detail.XML), "MissingControllerDriverATSs": controllersWithoutDriverATS(detail.XML), "MissingControllerDriverPackeds": controllersWithoutDriverPacked(detail.XML), "MissingControllerPagePerVQs": controllersWithoutPagePerVQ(detail.XML), "MissingControllerIOEventFDs": controllersWithoutIOEventFD(detail.XML), "MissingControllerDriverIOThreads": controllersWithoutDriverIOThread(detail.XML), "MissingControllerIOThreadMappings": controllersWithoutIOThreadMapping(detail.XML), "MissingVirtioSerialControllerPorts": virtioSerialControllersWithoutPorts(detail.XML), "MissingVirtioSerialControllerVectors": virtioSerialControllersWithoutVectors(detail.XML), "MissingNVMeControllerSerials": nvmeControllersWithoutSerial(detail.XML), "MissingUSBControllerStartPorts": usbControllersWithoutStartPort(detail.XML), "MissingXenbusGrantFrames": xenbusControllersWithoutGrantFrames(detail.XML), "MissingXenbusEventChannels": xenbusControllersWithoutEventChannels(detail.XML), "MissingHostdevType": hostdevsWithoutType(detail.XML), "MissingHostdevAliases": hostdevsWithoutAlias(detail.XML), "MissingHostdevModes": hostdevsWithoutMode(detail.XML), "MissingHostdevDriver": hostdevsWithoutDriver(detail.XML), "MissingHostdevManaged": hostdevsWithoutManaged(detail.XML), "MissingHostdevStartup": hostdevsWithoutStartupPolicy(detail.XML), "MissingHostdevBootOrders": hostdevsWithInvalidBootOrder(detail.XML), "MissingHostdevBootLoadparms": hostdevsWithInvalidBootLoadparm(detail.XML), "MissingHostdevROMEnabled": hostdevsWithInvalidROMEnabled(detail.XML), "MissingHostdevROMBar": hostdevsWithInvalidROMBar(detail.XML), "MissingHostdevROMFile": hostdevsWithInvalidROMFile(detail.XML), "MissingHostdevACPIIndexes": hostdevsWithInvalidACPIIndex(detail.XML), "MissingHostdevACPINodeSets": hostdevsWithInvalidACPINodeSet(detail.XML), "MissingHostdevGuestResets": hostdevsWithInvalidGuestReset(detail.XML), "MissingHostdevUSBVendor": hostdevsWithInvalidUSBVendor(detail.XML), "MissingHostdevUSBProduct": hostdevsWithInvalidUSBProduct(detail.XML), "MissingHostdevWriteFilterings": hostdevsWithInvalidWriteFiltering(detail.XML), "MissingHostdevRAMFBs": hostdevsWithInvalidRAMFB(detail.XML), "MissingHostdevDisplays": hostdevsWithInvalidDisplay(detail.XML), "MissingHostdevAddressTypes": hostdevsWithInvalidAddressType(detail.XML), "MissingHostdevReadOnly": hostdevsWithInvalidReadOnly(detail.XML), "MissingHostdevShareable": hostdevsWithInvalidShareable(detail.XML), "MissingHostdevTeaming": hostdevsWithInvalidTeaming(detail.XML), "MissingHostdevSGIO": hostdevsWithInvalidSGIO(detail.XML), "MissingHostdevRawIO": hostdevsWithInvalidRawIO(detail.XML), "MissingHostdevSCSIProtocol": hostdevsWithInvalidSCSIProtocol(detail.XML), "MissingHostdevSCSISourceName": hostdevsWithBlankSCSISourceName(detail.XML), "MissingHostdevSCSISourceHost": hostdevsWithBlankSCSISourceHost(detail.XML), "MissingHostdevSCSISourcePort": hostdevsWithInvalidSCSISourcePort(detail.XML), "MissingHostdevSCSIAuthUsername": hostdevsWithInvalidSCSIAuthUsername(detail.XML), "MissingHostdevSCSIAuthSecret": hostdevsWithInvalidSCSIAuthSecret(detail.XML),
		"MissingHostdevSCSIInitiator": hostdevsWithBlankSCSIInitiator(detail.XML),
		"MissingHostdevSCSIAdapter":   hostdevsWithInvalidSCSIAdapter(detail.XML), "MissingHostdevSCSISourceBus": hostdevsWithInvalidSCSISourceBus(detail.XML), "MissingHostdevSCSISourceTarget": hostdevsWithInvalidSCSISourceTarget(detail.XML), "MissingHostdevSCSISourceUnit": hostdevsWithInvalidSCSISourceUnit(detail.XML), "MissingHostdevSCSIHostWWPN": hostdevsWithInvalidSCSIHostWWPN(detail.XML), "MissingHostdevStorageBlockPath": hostdevsWithInvalidStorageBlockPath(detail.XML), "MissingHostdevMiscCharPath": hostdevsWithInvalidMiscCharPath(detail.XML), "MissingHostdevNetInterface": hostdevsWithBlankNetInterface(detail.XML), "MissingHostdevSCSIHostProtocol": hostdevsWithInvalidSCSIHostProtocol(detail.XML), "MissingHostdevMdevModel": hostdevsWithInvalidMdevModel(detail.XML), "MissingHostdevMdevUUID": hostdevsWithInvalidMdevUUID(detail.XML), "MissingFilesystemType": filesystemsWithoutType(detail.XML), "MissingFilesystemDriver": filesystemsWithoutDriver(detail.XML), "MissingFilesystemWritePolicy": filesystemsWithoutWritePolicy(detail.XML), "MissingFilesystemMultidevs": filesystemsWithoutMultidevs(detail.XML), "MissingFilesystemFileMode": filesystemsWithoutFileMode(detail.XML), "MissingFilesystemDirectoryMode": filesystemsWithoutDirectoryMode(detail.XML), "MissingFilesystemModel": filesystemsWithoutModel(detail.XML), "MissingFilesystemHardLimit": filesystemsWithoutHardLimit(detail.XML), "MissingFilesystemSoftLimit": filesystemsWithoutSoftLimit(detail.XML), "MissingFilesystemSandbox": filesystemsWithoutSandbox(detail.XML), "MissingFilesystemXattr": filesystemsWithoutXattr(detail.XML), "MissingFilesystemCache": filesystemsWithoutCache(detail.XML), "MissingFilesystemLock": filesystemsWithoutLock(detail.XML), "MissingFilesystemThreadPool": filesystemsWithoutThreadPool(detail.XML), "MissingFilesystemOpenFiles": filesystemsWithoutOpenFiles(detail.XML), "MissingFilesystemDriverQueue": filesystemsWithoutDriverQueue(detail.XML), "MissingFilesystemDriverFormat": filesystemsWithoutDriverFormat(detail.XML), "MissingFilesystemDriverIOMMU": filesystemsWithoutDriverIOMMU(detail.XML), "MissingFilesystemDriverATS": filesystemsWithoutDriverATS(detail.XML), "MissingFilesystemFileSource": filesystemsWithoutFileSource(detail.XML), "MissingFilesystemDevSource": filesystemsWithoutDevSource(detail.XML), "MissingFilesystemSocketSource": filesystemsWithoutSocketSource(detail.XML), "MissingFilesystemUsageUnit": filesystemsWithoutUsageUnit(detail.XML), "MissingFilesystemBinaryPath": filesystemsWithoutBinaryPath(detail.XML), "MissingFilesystemUidMap": filesystemsWithoutUidMap(detail.XML), "MissingFilesystemGidMap": filesystemsWithoutGidMap(detail.XML), "MissingFilesystemTarget": filesystemsWithoutTarget(detail.XML), "MissingFilesystemAccess": filesystemsWithoutAccess(detail.XML), "MissingFilesystemReadonly": filesystemsWithoutReadonly(detail.XML), "MissingFilesystemSources": filesystemsWithoutSource(detail.XML), "MissingFilesystemBootOrders": filesystemsWithInvalidBootOrder(detail.XML), "MissingFilesystemBootLoadparms": filesystemsWithInvalidBootLoadparm(detail.XML), "MissingGraphicsType": graphicsWithoutType(detail.XML), "MissingGraphicsCompression": graphicsWithoutCompression(detail.XML), "MissingGraphicsPowerControl": graphicsWithoutPowerControl(detail.XML), "MissingGraphicsDefaultMode": graphicsWithoutDefaultMode(detail.XML), "MissingGraphicsImageCompression": graphicsWithoutImageCompression(detail.XML), "MissingGraphicsStreamingMode": graphicsWithoutStreamingMode(detail.XML), "MissingGraphicsClipboard": graphicsWithoutClipboard(detail.XML), "MissingGraphicsMouseMode": graphicsWithoutMouseMode(detail.XML), "MissingGraphicsJPEGCompression": graphicsWithoutJPEGCompression(detail.XML), "MissingGraphicsZlibCompression": graphicsWithoutZlibCompression(detail.XML), "MissingGraphicsPlaybackCompression": graphicsWithoutPlaybackCompression(detail.XML), "MissingGraphicsGLEnable": graphicsWithoutGLEnable(detail.XML), "MissingGraphicsGLRenderNode": graphicsWithoutGLRenderNode(detail.XML), "MissingGraphicsAudioID": graphicsWithoutAudioID(detail.XML), "MissingGraphicsDBusAddress": graphicsWithoutDBusAddress(detail.XML), "MissingGraphicsP2P": graphicsWithoutP2P(detail.XML), "MissingGraphicsDisplay": graphicsWithoutDisplay(detail.XML), "MissingGraphicsXAuth": graphicsWithoutXAuth(detail.XML), "MissingGraphicsFullscreen": graphicsWithoutFullscreen(detail.XML), "MissingGraphicsSocket": graphicsWithoutSocket(detail.XML), "MissingGraphicsMultiUser": graphicsWithoutMultiUser(detail.XML), "MissingGraphicsWait": graphicsWithoutWait(detail.XML), "MissingGraphicsReplaceUser": graphicsWithoutReplaceUser(detail.XML), "MissingGraphicsChannelName": graphicsWithoutChannelName(detail.XML), "MissingGraphicsChannelMode": graphicsWithoutChannelMode(detail.XML), "MissingHubType": hubsWithoutType(detail.XML), "MissingHubAddresses": hubsWithoutAddress(detail.XML), "MissingHubAliases": hubsWithoutAlias(detail.XML), "MissingHubAddressDetails": hubsWithMissingAddressDetail(detail.XML), "MissingGraphicsUsername": graphicsWithoutUsername(detail.XML), "MissingGraphicsFileTransfer": graphicsWithoutFileTransfer(detail.XML), "MissingGraphicsListenType": graphicsWithoutListenType(detail.XML), "MissingGraphicsPort": graphicsWithoutPort(detail.XML), "MissingGraphicsAutoport": graphicsWithoutAutoport(detail.XML), "MissingGraphicsPassword": graphicsWithoutPassword(graphicsXML), "MissingGraphicsKeymap": graphicsWithoutKeymap(detail.XML), "MissingGraphicsWebsocket": graphicsWithoutWebsocket(detail.XML), "MissingGraphicsTLSPort": graphicsWithoutTLSPort(detail.XML), "MissingGraphicsPasswordExpiry": graphicsWithoutPasswordExpiry(graphicsXML), "MissingGraphicsConnected": graphicsWithoutConnected(detail.XML), "MissingGraphicsSharePolicy": graphicsWithoutSharePolicy(detail.XML), "MissingGraphicsAddresses": graphicsWithoutAddress(detail.XML), "MissingNICType": nicsWithoutType(detail.XML), "MissingNICTarget": nicsWithoutTarget(detail.XML), "MissingNICDriver": nicsWithoutDriver(detail.XML), "MissingNICBackend": nicsWithoutBackend(detail.XML), "MissingNICVirtualPort": nicsWithoutVirtualPort(detail.XML), "MissingNICModel": nicsWithoutModel(detail.XML), "MissingNICMTU": nicsWithoutMTUSize(detail.XML), "MissingNICAlias": nicsWithoutAlias(detail.XML), "MissingNICFilter": nicsWithoutFilter(detail.XML), "MissingNICScript": nicsWithoutScript(detail.XML), "MissingNICAddress": nicsWithoutAddress(detail.XML), "IOMMUIntremapOff": intelIOMMUWithoutIntremap(detail.XML), "IOMMUCachingModeOff": intelIOMMUWithoutCachingMode(detail.XML), "IOMMUIOTLBOff": intelIOMMUWithoutIOTLB(detail.XML), "IOMMUEIMOff": intelIOMMUWithoutEIM(detail.XML), "IOMMUAddressWidthBlank": intelIOMMUWithoutAddressWidth(detail.XML), "IOMMUDMATranslationOff": intelIOMMUWithoutDMATranslation(detail.XML), "IOMMUPassthroughOff": intelIOMMUWithoutPassthrough(detail.XML), "IOMMUXTSUPOff": intelIOMMUWithoutXTSUP(detail.XML), "IDEOptical": ideOpticalDrives(detail.XML), "BlankCDROMCache": blankCacheOpticalDrives(detail.XML), "BlankDiskIO": blankIODisks(detail.XML), "BlankDiskWriteError": blankWriteErrorDisks(detail.XML), "MissingDiskReadError": disksWithoutReadError(detail.XML), "BlankDiskZeroes": blankZeroesDisks(detail.XML), "BlankDiskStartup": blankStartupDisks(detail.XML), "BlankDiskBootOrder": disksWithoutBootOrder(detail.XML), "MissingDiskBootOrders": disksWithInvalidBootOrder(detail.XML), "MissingDiskBootLoadparms": disksWithInvalidBootLoadparm(detail.XML), "MissingDiskAliases": disksWithoutAlias(detail.XML), "MissingDiskACPIIndexes": disksWithoutACPIIndex(detail.XML), "MissingDiskACPINodeSets": disksWithoutACPINodeSet(detail.XML), "BlankDiskCopyOnRead": blankCopyOnReadDisks(detail.XML), "SingleQueueDisks": singleQueueVirtioDisks(detail.XML), "UnnumberedIOThreadDisks": virtioDisksWithoutIOThread(detail.XML), "OpenIOEventFDDisks": virtioDisksWithoutIOEventFDOff(detail.XML), "OpenEventIdxDisks": virtioDisksWithoutEventIdxOff(detail.XML), "SplitRingDisks": virtioDisksWithoutPackedOn(detail.XML), "SharedPageDisks": virtioDisksWithoutPagePerVQ(detail.XML), "DefaultDepthDisks": virtioDisksWithoutQueueSize(detail.XML), "UntranslatedDisks": virtioDisksWithoutIOMMU(detail.XML), "ATSOffDisks": virtioDisksWithoutATS(detail.XML), "DefaultAIODisks": virtioDisksWithoutAIO(detail.XML), "DefaultLogicalBlockDisks": virtioDisksWithoutLogicalBlock(detail.XML), "DefaultPhysicalBlockDisks": virtioDisksWithoutPhysicalBlock(detail.XML), "DefaultDiscardGranularityDisks": virtioDisksWithoutDiscardGranularity(detail.XML), "DiscardNoUnrefDisks": disksWithoutDiscardNoUnref(detail.XML), "BlankRotationRateDisks": disksWithoutRotationRate(detail.XML), "MissingDiskSerials": disksWithoutSerial(detail.XML), "MissingDiskWWNs": disksWithoutWWN(detail.XML), "MissingDiskVendors": disksWithoutVendor(detail.XML), "MissingDiskProducts": disksWithoutProduct(detail.XML), "MissingDiskBuses": disksWithoutBus(detail.XML), "MissingDiskKinds": disksWithoutDeviceKind(detail.XML), "MissingDiskRemovables": disksWithoutRemovable(detail.XML), "MissingDiskForceAccess": disksWithoutForceAccess(detail.XML), "MissingDiskBackendDomains": disksWithoutBackendDomain(detail.XML), "MissingDiskGeometryTranslations": disksWithoutGeometryTranslation(detail.XML), "MissingDiskStorageSlices": disksWithoutStorageSlice(detail.XML), "MissingDiskFileDescriptorGroups": disksWithoutFileDescriptorGroup(detail.XML), "MissingDiskMetadataCaches": disksWithoutMetadataCache(detail.XML), "MissingDiskStatisticIntervals": disksWithoutStatisticInterval(detail.XML), "MissingDiskNetworkReadaheads": disksWithoutNetworkReadahead(detail.XML), "MissingDiskNetworkTimeouts": disksWithoutNetworkTimeout(detail.XML), "MissingDiskNetworkQueries": disksWithoutNetworkQuery(detail.XML), "MissingDiskTLSHostnames": disksWithoutTLSHostname(detail.XML), "MissingDiskHostTransports": disksWithoutHostTransport(detail.XML), "MissingDiskSSLVerifies": disksWithoutSSLVerify(detail.XML), "MissingDiskNetworkCookies": disksWithoutNetworkCookie(detail.XML), "MissingDiskKnownHosts": disksWithoutKnownHosts(detail.XML), "MissingDiskSSHIdentities": disksWithoutSSHIdentity(detail.XML), "MissingDiskNBDReconnects": disksWithoutNBDReconnect(detail.XML), "MissingDiskLogicalBlocks": disksWithoutLogicalBlock(detail.XML), "MissingDiskPhysicalBlocks": disksWithoutPhysicalBlock(detail.XML), "MissingDiskDiscardGranularities": disksWithoutDiscardGranularity(detail.XML), "MissingDiskShareBackings": disksWithoutShareBacking(detail.XML), "MissingDiskThrottleFilterGroups": disksWithoutThrottleFilterGroup(detail.XML), "MissingDiskTargets": disksWithoutTarget(detail.XML), "MissingDiskAddresses": disksWithoutAddress(detail.XML), "MissingDiskGeometries": disksWithoutGeometry(detail.XML), "MissingDiskSnapshotPolicies": disksWithoutSnapshotPolicy(detail.XML), "TransientDisks": transientDisks(detail.XML), "MissingDiskDriverNames": disksWithoutDriverName(detail.XML), "MissingDiskIOThreads": disksWithoutIOThread(detail.XML), "MissingDiskRawIO": disksWithoutRawIO(detail.XML), "MissingDiskSGIO": disksWithoutSGIO(detail.XML), "MissingDiskSecLabel": disksWithoutSecLabel(detail.XML), "MissingDiskFormats": disksWithoutFormat(detail.XML), "MissingDiskEncryptionFormats": disksWithoutEncryptionFormat(detail.XML), "MissingDiskEncryptionSecrets": disksWithoutEncryptionSecret(detail.XML), "MissingDiskReservations": disksWithoutReservation(detail.XML), "MissingDiskTrays": disksWithoutTray(detail.XML), "DiskBackingChains": disksWithBackingStore(detail.XML), "MissingDiskSourceIndexes": disksWithoutSourceIndex(detail.XML), "MissingDiskProtocols": disksWithoutProtocol(detail.XML), "MissingDiskAuth": disksWithoutAuth(detail.XML), "MissingDiskAuthTypes": disksWithoutAuthType(detail.XML), "MissingDiskAuthSecrets": disksWithoutAuthSecret(detail.XML), "MissingDiskHosts": disksWithoutHost(detail.XML), "MissingDiskHostPorts": disksWithoutHostPort(detail.XML), "MissingDiskLease": leasesWithoutIdentity(detail.XML), "MissingLeaseLockspaces": leasesWithoutLockspace(detail.XML), "MissingLeaseKey": leasesWithoutKey(detail.XML), "MissingLeaseOffsets": leasesWithoutOffset(detail.XML), "DefaultMaxSectorsDisks": virtioDisksWithoutMaxSectors(detail.XML), "DefaultMaxTransferDisks": virtioDisksWithoutMaxTransfer(detail.XML), "DefaultLogicalSectorDisks": virtioDisksWithoutLogicalSector(detail.XML), "Video": parseVideo(detail.XML), "EmulatedVideo": emulatedVideoModel(detail.XML), "BlankVideoVRAM": blankVideoVRAM(detail.XML), "MissingVideoVRAM": videosWithoutVRAM(detail.XML), "MissingVideoModel": videosWithoutModel(detail.XML), "MissingVideoResolution": videosWithoutResolution(detail.XML), "MissingVideoBus": videosWithoutBus(detail.XML), "MissingVideoAddresses": videosWithoutAddress(detail.XML), "BlankVideoHeads": blankVideoHeads(detail.XML), "MissingVideoHeadCount": videosWithoutHeadCount(detail.XML), "BlankVideoVGAMem": blankVideoVGAMem(detail.XML), "MissingVideoVGAMem": videosWithoutVGAMem(detail.XML), "BlankVideoVGAConf": blankVideoVGAConf(detail.XML), "MissingVideoVGAConf": videosWithoutVGAConf(detail.XML), "BlankVideoPrimary": blankVideoPrimary(detail.XML), "MissingVideoPrimary": videosWithoutPrimary(detail.XML), "BlankVideoAccel3D": blankVideoAccel3D(detail.XML), "MissingVideoAccel3D": videosWithoutAccel3D(detail.XML), "BlankVideoEDID": blankVideoEDID(detail.XML), "MissingVideoEDID": videosWithoutEDID(detail.XML), "BlankVideoAccel2D": blankVideoAccel2D(detail.XML), "MissingVideoAccel2D": videosWithoutAccel2D(detail.XML), "BlankVideoVRAM64": blankVideoVRAM64(detail.XML), "MissingVideoVRAM64": videosWithoutVRAM64(detail.XML), "BlankVideoRenderNode": blankVideoRenderNode(detail.XML), "MissingVideoRenderNode": videosWithoutRenderNode(detail.XML), "BlankVideoBlob": blankVideoBlob(detail.XML), "MissingVideoBlob": videosWithoutBlob(detail.XML), "EmulatedSound": emulatedSoundModel(detail.XML), "SoundMultichannelOff": soundWithoutMultichannel(detail.XML), "MissingSoundMultichannel": soundsWithoutMultichannel(detail.XML), "MissingSoundModel": soundsWithoutModel(detail.XML), "MissingSoundAddresses": soundsWithoutAddress(detail.XML), "SoundCodecBlank": soundWithoutCodec(detail.XML), "MissingSoundCodecType": soundsWithoutCodecType(detail.XML), "SoundStreamsBlank": soundWithoutStreams(detail.XML), "MissingSoundStreamCount": soundsWithoutStreamCount(detail.XML), "SoundAudioBlank": soundWithoutAudio(detail.XML), "MissingSoundAudio": soundsWithoutAudioID(detail.XML), "MissingSoundDriverIOMMUs": soundsWithoutDriverIOMMU(detail.XML), "MissingSoundDriverATSs": soundsWithoutDriverATS(detail.XML), "MissingSoundDriverPackeds": soundsWithoutDriverPacked(detail.XML), "MissingSoundPagePerVQs": soundsWithoutPagePerVQ(detail.XML), "MissingSoundAliases": soundsWithoutAlias(detail.XML), "MissingSoundACPIIndexes": soundsWithoutACPIIndex(detail.XML), "MissingSoundACPINodeSets": soundsWithoutACPINodeSet(detail.XML), "MissingSoundAddressDetails": soundsWithMissingAddressDetail(detail.XML), "MissingAudioType": audiosWithoutType(detail.XML), "MissingAudioID": audiosWithoutID(detail.XML), "MissingAudioTimerPeriods": audiosWithoutTimerPeriod(detail.XML), "MissingAudioMixingEngines": audiosWithoutMixingEngine(detail.XML), "MissingAudioFixedSettings": audiosWithoutFixedSettings(detail.XML), "MissingAudioVoices": audiosWithoutVoices(detail.XML), "MissingAudioBufferLengths": audiosWithoutBufferLength(detail.XML), "MissingAudioSampleFrequencies": audiosWithoutSampleFrequency(detail.XML), "MissingAudioSampleChannels": audiosWithoutSampleChannels(detail.XML), "MissingAudioSampleFormats": audiosWithoutSampleFormat(detail.XML), "MissingAudioBufferCounts": audiosWithoutBufferCount(detail.XML), "MissingAudioTryPolls": audiosWithoutTryPoll(detail.XML), "MissingAudioTryMMaps": audiosWithoutTryMMap(detail.XML), "MissingAudioExclusives": audiosWithoutExclusive(detail.XML), "MissingAudioDSPPolicies": audiosWithoutDSPPolicy(detail.XML), "MissingAudioRuntimeDirs": audiosWithoutRuntimeDir(detail.XML), "MissingAudioSDLDrivers": audiosWithoutSDLDriver(detail.XML), "MissingAudioDeviceNodes": audiosWithoutDeviceNode(detail.XML), "MissingAudioRecordPaths": audiosWithoutRecordPath(detail.XML), "MissingAudioServerNames": audiosWithoutServerName(detail.XML), "MissingAudioClientNames": audiosWithoutClientName(detail.XML), "MissingAudioConnectPorts": audiosWithoutConnectPorts(detail.XML), "MissingAudioExactNames": audiosWithoutExactName(detail.XML), "MissingAudioDeviceNames": audiosWithoutDeviceName(detail.XML), "MissingAudioStreamNames": audiosWithoutStreamName(detail.XML), "MissingAudioLatencies": audiosWithoutLatency(detail.XML),
		"MissingAudioBufferCountBackends": audiosWithoutBufferCountBackend(detail.XML), "MissingTablet": missingPointerTablet(detail.XML), "MissingInputBus": inputsWithoutBus(detail.XML), "MissingInputType": inputsWithoutType(detail.XML), "MissingInputGrab": inputsWithoutGrab(detail.XML), "MissingInputGrabToggle": inputsWithoutGrabToggle(detail.XML), "MissingInputDriverIOMMUs": inputsWithoutDriverIOMMU(detail.XML), "MissingInputDriverATSs": inputsWithoutDriverATS(detail.XML), "MissingInputDriverPackeds": inputsWithoutDriverPacked(detail.XML), "MissingInputDriverPagePerVQs": inputsWithoutDriverPagePerVQ(detail.XML), "MissingInputRepeat": inputsWithoutRepeat(detail.XML), "MissingInputAddresses": inputsWithoutAddress(detail.XML), "MissingInputAddressDetails": inputsWithMissingAddressDetail(detail.XML), "MissingInputAliases": inputsWithoutAlias(detail.XML), "MissingInputACPIIndexes": inputsWithoutACPIIndex(detail.XML), "MissingInputACPINodeSets": inputsWithoutACPINodeSet(detail.XML), "MissingACPI": missingACPI(detail.XML), "MissingAPIC": missingAPIC(detail.XML), "MissingAPICEOI": missingAPICEOI(detail.XML), "MissingAsyncTeardown": missingAsyncTeardown(detail.XML), "MissingRAS": missingRAS(detail.XML), "MissingPS2": missingPS2(detail.XML), "MissingPAE": missingPAE(detail.XML), "MissingSMM": missingSMM(detail.XML), "MissingSMMTSEG": missingSMMTSEG(detail.XML), "OpenVMPort": openVMPort(detail.XML), "MissingHyperVRelaxed": missingHyperVRelaxed(detail.XML), "MissingHyperVVapic": missingHyperVVapic(detail.XML), "MissingHyperVSpinlocks": missingHyperVSpinlocks(detail.XML), "MissingHyperVSpinlocksRetries": missingHyperVSpinlocksRetries(detail.XML), "MissingHyperVSynic": missingHyperVSynic(detail.XML), "MissingHyperVStimer": missingHyperVStimer(detail.XML), "MissingHyperVStimerDirect": missingHyperVStimerDirect(detail.XML), "MissingHyperVVPIndex": missingHyperVVPIndex(detail.XML), "MissingHyperVTLBFlush": missingHyperVTLBFlush(detail.XML), "MissingHyperVTLBFlushDirect": missingHyperVTLBFlushDirect(detail.XML), "MissingHyperVTLBFlushExtended": missingHyperVTLBFlushExtended(detail.XML), "MissingHyperVIPI": missingHyperVIPI(detail.XML), "MissingHyperVFrequencies": missingHyperVFrequencies(detail.XML), "MissingHyperVVendorID": missingHyperVVendorID(detail.XML), "MissingHyperVReset": missingHyperVReset(detail.XML), "MissingHyperVRuntime": missingHyperVRuntime(detail.XML), "MissingHyperVReenlightenment": missingHyperVReenlightenment(detail.XML), "MissingHyperVEVMCS": missingHyperVEVMCS(detail.XML), "MissingNestedHV": missingNestedHV(detail.XML), "MissingHyperVAVIC": missingHyperVAVIC(detail.XML), "MissingHyperVEMSRBitmap": missingHyperVEMSRBitmap(detail.XML), "MissingHyperVXMMInput": missingHyperVXMMInput(detail.XML), "MissingKVMHidden": missingKVMHidden(detail.XML), "MissingKVMHintDedicated": missingKVMHintDedicated(detail.XML), "MissingKVMPollControl": missingKVMPollControl(detail.XML), "MissingKVMPvIPI": missingKVMPvIPI(detail.XML), "MissingKVMPvEOI": missingKVMPvEOI(detail.XML), "MissingKVMDirtyRing": missingKVMDirtyRing(detail.XML), "MissingKVMDirtyRingSize": missingKVMDirtyRingSize(detail.XML), "MissingMSRsUnknown": missingMSRsUnknown(detail.XML), "MissingPVSpinlock": missingPVSpinlock(detail.XML), "MissingHAP": missingHAP(detail.XML), "MissingVMCoreInfo": missingVMCoreInfo(detail.XML), "MissingPanicModel": panicsWithoutModel(detail.XML), "MissingPanicAction": panicsWithoutAction(detail.XML), "MissingPanicAddresses": panicsWithoutAddress(detail.XML), "MissingPanicAddressDetails": panicsWithMissingAddressDetail(detail.XML), "MissingPanicAliases": panicsWithoutAlias(detail.XML), "MissingIOAPICDriver": missingIOAPICDriver(detail.XML), "MissingTSCParavirt": missingTSCParavirt(detail.XML), "MissingTSCFrequency": missingTSCFrequency(detail.XML), "MissingBalloon": missingMemoryBalloon(detail.XML), "MissingBalloonModel": balloonsWithoutModel(detail.XML), "MissingBalloonAddresses": balloonsWithoutAddress(detail.XML), "MissingBalloonDriverIOMMUs": balloonsWithoutDriverIOMMU(detail.XML), "MissingBalloonDriverATSs": balloonsWithoutDriverATS(detail.XML), "MissingBalloonDriverPackeds": balloonsWithoutDriverPacked(detail.XML), "MissingBalloonPagePerVQs": balloonsWithoutPagePerVQ(detail.XML), "MissingBalloonAliases": balloonsWithoutAlias(detail.XML), "MissingBalloonACPIIndexes": balloonsWithoutACPIIndex(detail.XML), "MissingBalloonACPINodeSets": balloonsWithoutACPINodeSet(detail.XML), "BalloonAutodeflate": balloonWithoutAutodeflate(detail.XML), "BalloonFreePage": balloonWithoutFreePageReporting(detail.XML), "BalloonStatsPeriod": balloonWithoutStatsPeriod(detail.XML), "BalloonDeflateOnOOM": balloonWithoutDeflateOnOOM(detail.XML), "FlatMemory": memoryWithoutHeadroom(detail.XML), "MissingHugepages": missingHugepages(detail.XML), "MissingMemorySource": missingMemorySource(detail.XML), "SharedGuestPages": sharedGuestPages(detail.XML), "MissingMemoryAccess": missingMemoryAccess(detail.XML), "UnlockedGuestMemory": unlockedGuestMemory(detail.XML), "MissingMemoryHardLimit": missingMemoryHardLimit(detail.XML), "MissingMemoryAllocation": missingMemoryAllocation(detail.XML), "MissingMemorySoftLimit": missingMemorySoftLimit(detail.XML), "MissingMemorySwapHardLimit": missingMemorySwapHardLimit(detail.XML), "MissingMemoryMinGuarantee": missingMemoryMinGuarantee(detail.XML), "MissingMemoryTune": missingMemoryTune(detail.XML), "MissingDiskIOWeight": missingDiskIOWeight(detail.XML), "MissingDiskDeviceWeight": missingDiskDeviceWeight(detail.XML), "MissingDiskTotalBytes": missingDiskTotalBytes(detail.XML), "MissingDiskTotalIOPS": missingDiskTotalIOPS(detail.XML), "MissingDiskBurstIOPS": missingDiskBurstIOPS(detail.XML), "MissingDiskBurstBytes": missingDiskBurstBytes(detail.XML), "MissingDiskReadBytes": missingDiskReadBytes(detail.XML), "MissingDiskDeviceReadBytes": missingDiskDeviceReadBytes(detail.XML), "MissingDiskWriteBytes": missingDiskWriteBytes(detail.XML), "MissingDiskDeviceWriteBytes": missingDiskDeviceWriteBytes(detail.XML), "MissingDiskReadIOPS": missingDiskReadIOPS(detail.XML), "MissingDiskDeviceReadIOPS": missingDiskDeviceReadIOPS(detail.XML), "MissingDiskWriteIOPS": missingDiskWriteIOPS(detail.XML), "MissingDiskDeviceWriteIOPS": missingDiskDeviceWriteIOPS(detail.XML), "MissingDiskReadBurstBytes": missingDiskReadBurstBytes(detail.XML), "MissingDiskWriteBurstBytes": missingDiskWriteBurstBytes(detail.XML), "MissingDiskReadBurstIOPS": missingDiskReadBurstIOPS(detail.XML), "MissingDiskWriteBurstIOPS": missingDiskWriteBurstIOPS(detail.XML), "MissingDiskIOPSSize": missingDiskIOPSSize(detail.XML), "MissingDiskGroupName": missingDiskGroupName(detail.XML), "MissingCPUShares": missingCPUShares(detail.XML), "MissingCPUPeriodQuota": missingCPUPeriodQuota(detail.XML), "MissingCPUGlobalPeriod": missingCPUGlobalPeriod(detail.XML), "MissingEmulatorPin": missingEmulatorPin(detail.XML), "MissingIOThreadPin": missingIOThreadPin(detail.XML), "MissingVCPUSched": missingVCPUSched(detail.XML), "MissingVCPUSchedPriority": missingVCPUSchedPriority(detail.XML), "MissingVCPUSchedShares": missingVCPUSchedShares(detail.XML), "MissingVCPUPin": missingVCPUPin(detail.XML), "MissingEmulatorPeriod": missingEmulatorPeriod(detail.XML), "MissingEmulatorSched": missingEmulatorSched(detail.XML), "MissingEmulatorSchedPriority": missingEmulatorSchedPriority(detail.XML), "MissingEmulatorSchedShares": missingEmulatorSchedShares(detail.XML), "MissingIOThreadPeriod": missingIOThreadPeriod(detail.XML), "MissingIOThreadSched": missingIOThreadSched(detail.XML), "MissingIOThreadSchedPriority": missingIOThreadSchedPriority(detail.XML), "MissingIOThreadSchedShares": missingIOThreadSchedShares(detail.XML), "MissingCPUCacheTune": missingCPUCacheTune(detail.XML), "MissingEnergyTune": missingEnergyTune(detail.XML), "MissingNUMAMemoryMode": missingNUMAMemoryMode(detail.XML), "MissingNUMAMemNode": missingNUMAMemNode(detail.XML), "DefaultCPU": defaultCPUMode(detail.XML), "BlankCPUTopology": cpuWithoutTopology(detail.XML), "OpenCPUCheck": openCPUCheck(detail.XML), "OpenCPUMigratable": openCPUMigratable(detail.XML), "OpenCPUPMU": openCPUPMU(detail.XML), "ClockOffset": nonUTCClock(detail.XML), "InvalidClockAdjustment": invalidClockAdjustment(detail.XML), "InvalidClockTimezone": invalidClockTimezone(detail.XML), "InvalidClockBasis": invalidClockBasis(detail.XML), "InvalidClockStart": invalidClockStart(detail.XML), "InvalidSuspendToMem": invalidSuspendToMem(detail.XML), "InvalidSuspendToDisk": invalidSuspendToDisk(detail.XML), "InvalidKeywrapCipherName": invalidKeywrapCipherName(detail.XML), "InvalidKeywrapCipherState": invalidKeywrapCipherState(detail.XML), "InvalidPerfEventName": invalidPerfEventName(detail.XML), "InvalidLaunchSecurityType": invalidLaunchSecurityType(detail.XML), "InvalidLaunchSecurityPolicy": invalidLaunchSecurityPolicy(detail.XML), "InvalidLaunchSecurityCbitpos": invalidLaunchSecurityCbitpos(detail.XML), "InvalidLaunchSecurityReducedPhysBits": invalidLaunchSecurityReducedPhysBits(detail.XML), "InvalidLaunchSecurityKernelHashes": invalidLaunchSecurityKernelHashes(detail.XML), "InvalidLaunchSecurityAuthorKey": invalidLaunchSecurityAuthorKey(detail.XML), "InvalidLaunchSecurityHandle": invalidLaunchSecurityHandle(detail.XML), "InvalidLaunchSecurityDHCert": invalidLaunchSecurityDHCert(detail.XML), "InvalidLaunchSecuritySession": invalidLaunchSecuritySession(detail.XML), "InvalidLaunchSecurityGuestWorkaround": invalidLaunchSecurityGuestWorkaround(detail.XML), "InvalidLaunchSecurityIDBlock": invalidLaunchSecurityIDBlock(detail.XML), "InvalidLaunchSecurityIDAuth": invalidLaunchSecurityIDAuth(detail.XML), "InvalidLaunchSecurityHostData": invalidLaunchSecurityHostData(detail.XML), "InvalidLaunchSecurityVCEK": invalidLaunchSecurityVCEK(detail.XML), "InvalidLaunchSecurityTDXPolicy": invalidLaunchSecurityTDXPolicy(detail.XML), "InvalidLaunchSecurityMRConfigID": invalidLaunchSecurityMRConfigID(detail.XML), "InvalidLaunchSecurityMROwner": invalidLaunchSecurityMROwner(detail.XML), "InvalidLaunchSecurityMROwnerConfig": invalidLaunchSecurityMROwnerConfig(detail.XML), "InvalidLaunchSecurityQuoteGenerationPath": invalidLaunchSecurityQuoteGenerationPath(detail.XML), "InvalidFirmwareFeatureEnabled": invalidFirmwareFeatureEnabled(detail.XML), "InvalidFirmwareFeatureName": invalidFirmwareFeatureName(detail.XML), "InvalidLoaderReadonly": invalidLoaderReadonly(detail.XML), "InvalidLoaderType": invalidLoaderType(detail.XML), "InvalidLoaderSecure": invalidLoaderSecure(detail.XML), "InvalidLoaderStateless": invalidLoaderStateless(detail.XML), "InvalidACPITableType": invalidACPITableType(detail.XML), "InvalidDirectKernel": invalidDirectKernel(detail.XML), "InvalidKernelCmdline": invalidKernelCmdline(detail.XML), "InvalidDeviceTree": invalidDeviceTree(detail.XML), "InvalidInitrd": invalidInitrd(detail.XML), "InvalidOSRoot": invalidOSRoot(detail.XML), "InvalidOSShim": invalidOSShim(detail.XML), "InvalidBootloader": invalidBootloader(detail.XML), "InvalidBootloaderArgs": invalidBootloaderArgs(detail.XML), "InvalidHPTResizing": invalidHPTResizing(detail.XML), "InvalidHPTMaxPageSize": invalidHPTMaxPageSize(detail.XML), "InvalidClockCatchupSlew": invalidClockCatchupSlew(detail.XML), "InvalidMemoryDumpCore": invalidMemoryDumpCore(detail.XML), "InvalidVCPUHotpluggable": invalidVCPUHotpluggable(detail.XML), "InvalidNICHostChecksums": nicsWithInvalidHostChecksum(detail.XML), "InvalidNICHostGSOs": nicsWithInvalidHostGSO(detail.XML), "InvalidNICHostTSO4s": nicsWithInvalidHostTSO4(detail.XML), "InvalidNICHostTSO6s": nicsWithInvalidHostTSO6(detail.XML), "InvalidNICHostECNs": nicsWithInvalidHostECN(detail.XML), "InvalidNICHostUFOs": nicsWithInvalidHostUFO(detail.XML), "InvalidNICHostMergedRxs": nicsWithInvalidHostMergedRx(detail.XML), "InvalidNICGuestCsums": nicsWithInvalidGuestCsum(detail.XML), "InvalidNICGuestTSO4s": nicsWithInvalidGuestTSO4(detail.XML), "InvalidNICGuestTSO6s": nicsWithInvalidGuestTSO6(detail.XML), "InvalidNICGuestECNs": nicsWithInvalidGuestECN(detail.XML), "InvalidNICGuestUFOs": nicsWithInvalidGuestUFO(detail.XML), "InvalidNICRSSes": nicsWithInvalidRSS(detail.XML), "InvalidNICHashReports": nicsWithInvalidHashReport(detail.XML), "InvalidNICQueues": nicsWithInvalidQueues(detail.XML), "InvalidNICRXQueueSizes": nicsWithInvalidRXQueueSize(detail.XML), "InvalidNICTXQueueSizes": nicsWithInvalidTXQueueSize(detail.XML), "InvalidNICTXModes": nicsWithInvalidTXMode(detail.XML), "InvalidNICIOEventFDs": nicsWithInvalidIOEventFD(detail.XML), "InvalidNICEventIdxs": nicsWithInvalidEventIdx(detail.XML), "InvalidNICIOMMUs": nicsWithInvalidIOMMU(detail.XML), "InvalidNICATSs": nicsWithInvalidATS(detail.XML), "InvalidNICPackeds": nicsWithInvalidPacked(detail.XML), "InvalidNICPagePerVQs": nicsWithInvalidPagePerVQ(detail.XML), "InvalidNICDriverNames": nicsWithInvalidDriverName(detail.XML), "InvalidNICTeamings": nicsWithInvalidTeaming(detail.XML), "InvalidNICTargetManaged": nicsWithInvalidTargetManaged(detail.XML), "MissingNICBackendDomains": nicsWithoutBackendDomain(detail.XML), "MissingNICDownscripts": nicsWithoutDownscript(detail.XML), "InvalidNICSendBuffers": nicsWithInvalidSendBuffer(detail.XML), "InvalidNVRAMTemplateFormat": invalidNVRAMTemplateFormat(detail.XML), "InvalidNVRAMFormat": invalidNVRAMFormat(detail.XML), "InvalidBootMenuEnable": invalidBootMenuEnable(detail.XML), "InvalidBootMenuTimeout": invalidBootMenuTimeout(detail.XML), "InvalidSMBIOSMode": invalidSMBIOSMode(detail.XML), "InvalidBIOSSerialOutput": invalidBIOSSerialOutput(detail.XML), "InvalidBIOSRebootTimeout": invalidBIOSRebootTimeout(detail.XML), "OpenHPET": openHPET(detail.XML), "OpenPIT": openPIT(detail.XML), "OpenRTC": openRTC(detail.XML), "MissingKVMClock": missingKVMClock(detail.XML), "MissingHypervClock": missingHypervClock(detail.XML), "LegacyMachine": legacyMachineType(detail.XML), "MissingSerial": missingVirtioSerial(detail.XML), "MissingSerialTargetType": serialsWithoutTargetType(detail.XML), "MissingSerialType": serialsWithoutType(detail.XML), "MissingSerialSourceMode": serialsWithoutSourceMode(detail.XML), "MissingSerialTargetPort": serialsWithoutTargetPort(detail.XML), "MissingParallelType": parallelsWithoutType(detail.XML), "MissingParallelSourceMode": parallelsWithoutSourceMode(detail.XML), "MissingParallelTarget": parallelsWithoutTarget(detail.XML), "MissingConsoleTargetType": consolesWithoutTargetType(detail.XML), "MissingConsoleSourceMode": consolesWithoutSourceMode(detail.XML), "MissingConsoleTargetPort": consolesWithoutTargetPort(detail.XML), "MissingChannelNames": channelsWithoutName(detail.XML), "MissingChannelTargetNames": channelsWithoutTargetName(detail.XML), "MissingChannelTargetType": channelsWithoutTargetType(detail.XML), "MissingChannelTargetPort": channelsWithoutTargetPort(detail.XML), "MissingChannelSource": channelsWithoutSource(detail.XML), "MissingChannelSourceMode": channelsWithoutSourceMode(detail.XML), "MissingVsockCID": vsocksWithoutCID(detail.XML), "MissingVsockAddresses": vsocksWithoutAddress(detail.XML), "MissingVsockAddressDetails": vsocksWithMissingAddressDetail(detail.XML), "MissingVsockModels": vsocksWithoutModel(detail.XML), "MissingVsockAliases": vsocksWithoutAlias(detail.XML), "MissingVsockACPIIndexes": vsocksWithoutACPIIndex(detail.XML), "MissingVsockACPINodeSets": vsocksWithoutACPINodeSet(detail.XML), "MissingVsockDriverIOMMUs": vsocksWithoutDriverIOMMU(detail.XML), "MissingVsockDriverATSs": vsocksWithoutDriverATS(detail.XML), "MissingVsockDriverPackeds": vsocksWithoutDriverPacked(detail.XML), "MissingVsockPagePerVQs": vsocksWithoutPagePerVQ(detail.XML), "MissingRedirdevType": redirdevsWithoutType(detail.XML), "MissingRedirdevStartup": redirdevsWithoutStartupPolicy(detail.XML), "MissingRedirdevBus": redirdevsWithoutBus(detail.XML), "MissingRedirdevAddresses": redirdevsWithoutAddress(detail.XML), "MissingRedirfilterAllow": redirfiltersWithoutAllow(detail.XML), "MissingRedirfilterClass": redirfiltersWithoutClass(detail.XML), "MissingRedirfilterVendor": redirfiltersWithoutVendor(detail.XML), "MissingRedirfilterProduct": redirfiltersWithoutProduct(detail.XML), "MissingRedirfilterVersion": redirfiltersWithoutVersion(detail.XML), "MissingRedirdevAliases": redirdevsWithoutAlias(detail.XML), "MissingNICBootOrders": nicsWithInvalidBootOrder(detail.XML), "MissingNICBootLoadparms": nicsWithInvalidBootLoadparm(detail.XML), "MissingRedirdevBootOrders": redirdevsWithInvalidBootOrder(detail.XML), "MissingRedirdevBootLoadparms": redirdevsWithInvalidBootLoadparm(detail.XML), "MissingRedirdevACPIIndexes": redirdevsWithInvalidACPIIndex(detail.XML), "MissingRedirdevACPINodeSets": redirdevsWithInvalidACPINodeSet(detail.XML), "MissingRedirdevAddressTypes": redirdevsWithInvalidAddressType(detail.XML), "MissingRedirdevAddressDetails": redirdevsWithMissingAddressDetail(detail.XML), "MissingRedirdevSourceModes": redirdevsWithInvalidSourceMode(detail.XML), "MissingRedirdevProtocols": redirdevsWithInvalidProtocol(detail.XML), "MissingRedirdevLogs": redirdevsWithInvalidLog(detail.XML), "MissingRedirdevSourcePaths": redirdevsWithInvalidSourcePath(detail.XML), "MissingRedirdevSourceHosts": redirdevsWithInvalidSourceHost(detail.XML), "MissingRedirdevSourceServices": redirdevsWithInvalidSourceService(detail.XML), "MissingRedirdevSourceChannels": redirdevsWithInvalidSourceChannel(detail.XML), "MissingRedirdevLogAppends": redirdevsWithInvalidLogAppend(detail.XML), "MissingRedirdevSourceTLSs": redirdevsWithInvalidSourceTLS(detail.XML), "MissingRedirdevSourceMasters": redirdevsWithInvalidSourceMaster(detail.XML), "MissingRedirdevSourceSlaves": redirdevsWithInvalidSourceSlave(detail.XML), "MissingRedirdevSourceReconnects": redirdevsWithInvalidSourceReconnect(detail.XML), "MissingRedirdevSourceReconnectTimeouts": redirdevsWithInvalidSourceReconnectTimeout(detail.XML), "MissingRedirdevSourceAppends": redirdevsWithInvalidSourceAppend(detail.XML), "MissingRedirdevSourceSecLabelRelabels": redirdevsWithInvalidSourceSecLabelRelabel(detail.XML), "MissingRedirdevSourceSecLabelSkips": redirdevsWithInvalidSourceSecLabelSkip(detail.XML), "MissingRedirdevSourceSecLabelModels": redirdevsWithInvalidSourceSecLabelModel(detail.XML), "MissingRedirdevSourceSecLabelLabels": redirdevsWithInvalidSourceSecLabelLabel(detail.XML), "MissingShmemName": shmemsWithoutName(detail.XML), "MissingShmemModel": shmemsWithoutModel(detail.XML), "MissingShmemRole": shmemsWithoutRole(detail.XML), "MissingShmemSizes": shmemsWithoutSize(detail.XML), "MissingShmemSizeUnit": shmemsWithoutSizeUnit(detail.XML), "MissingShmemMSIIOEventFDs": shmemsWithoutMSIIOEventFD(detail.XML), "MissingShmemMSISwitches": shmemsWithoutMSISwitch(detail.XML), "MissingShmemMSIVectors": shmemsWithoutMSIVectors(detail.XML), "MissingShmemServerPaths": shmemsWithoutServerPath(detail.XML), "MissingShmemAliases": shmemsWithoutAlias(detail.XML), "MissingShmemACPIIndexes": shmemsWithoutACPIIndex(detail.XML), "MissingShmemACPINodeSets": shmemsWithoutACPINodeSet(detail.XML), "MissingShmemAddresses": shmemsWithoutAddress(detail.XML), "MissingShmemAddressDetails": shmemsWithMissingAddressDetail(detail.XML), "GDB": parseGDB(detail.XML), "Boot": parseBootInventory(detail.XML), "FirmwareGap": firmwareOSMismatch(detail.XML), "InsecureUEFI": insecureUEFIBoot(detail.XML), "BackupAge": backupFreshness(detail.Backups, time.Now()), "UnbackedDisks": s.disksOutsideCheckpoints(r, host.ID, vmName, detail), "Snapshots": summarizeSnapshots(detail.Snapshots), "CDROMs": cdromMediaList(detail.BlockList), "DuplicateDisks": duplicateDiskMounts(detail.BlockList), "Leftovers": shutdownLeftovers(detail.Domain.State, cdromMediaList(detail.BlockList), vmDevices), "DeleteProtected": vmHasDeleteProtection(vmTags, vmName), "ProtectionGap": protectionMismatch(vmHasDeleteProtection(vmTags, vmName), s.vmHAProtected(r, host.ID, vmName)), "Topology": topology, "GuestOS": guestText(s, r, host.ID, vmName, "os"), "GuestHostname": guestText(s, r, host.ID, vmName, "hostname"), "GuestFilesystems": guestText(s, r, host.ID, vmName, "fs"), "QMPStatus": qmpPageQuery(s, r, host.ID, vmName, detail.Domain.State, "status"), "QMPBlock": qmpPageQuery(s, r, host.ID, vmName, detail.Domain.State, "block"),
	}}
	if len(detail.Warnings) > 0 {
		warning := strings.Join(detail.Warnings, "；") + "。虚拟机基本信息仍可查看，请检查主机连接和 libvirt 日志。"
		if data, ok := page.Data.(map[string]any); ok {
			data["VMWarnings"] = warning
		}
		if page.Flash == "" && strings.TrimSpace(r.URL.Query().Get("msg")) == "" {
			page.Flash = warning
			page.FlashType = "warn"
		}
	}
	s.render(w, r, "vm_detail", page)
}

func readableInfoValue(key, value string) string {
	if !strings.Contains(strings.ToLower(key), "memory") {
		return value
	}
	fields := strings.Fields(value)
	if len(fields) == 0 || !strings.EqualFold(fields[len(fields)-1], "KiB") {
		return value
	}
	number, err := strconv.ParseUint(strings.ReplaceAll(fields[0], ",", ""), 10, 64)
	if err != nil {
		return value
	}
	return formatBytes(number * 1024)
}

func parseKiBInfo(value string) uint64 {
	fields := strings.Fields(value)
	if len(fields) == 0 {
		return 0
	}
	number, err := strconv.ParseUint(fields[0], 10, 64)
	if err != nil {
		return 0
	}
	return number * 1024
}

func removableDiskTargets(devices []libvirt.BlockDevice) []libvirt.BlockDevice {
	out := make([]libvirt.BlockDevice, 0)
	for _, device := range devices {
		if device.Device == "disk" && strings.HasPrefix(strings.ToLower(device.Target), "sd") {
			out = append(out, device)
		}
	}
	return out
}

func vmActions(role, state, autostart string) []vmActionView {
	if role == "desktop" {
		switch strings.ToLower(strings.TrimSpace(state)) {
		case "shut off", "crashed":
			return []vmActionView{{Name: "start", Label: "启动", Primary: true}}
		case "running":
			return []vmActionView{{Name: "shutdown", Label: "正常关机"}}
		default:
			return nil
		}
	}
	if role != "admin" && role != "operator" {
		return nil
	}
	state = strings.ToLower(strings.TrimSpace(state))
	autostart = strings.ToLower(strings.TrimSpace(autostart))
	actions := make([]vmActionView, 0, 6)
	switch state {
	case "shut off", "crashed":
		actions = append(actions, vmActionView{Name: "start", Label: "启动", Primary: true}, vmActionView{Name: "managed-start", Label: "从休眠恢复"})
	case "running":
		actions = append(actions,
			vmActionView{Name: "shutdown", Label: "正常关机"},
			vmActionView{Name: "reboot", Label: "重启", Destructive: true, Confirm: "确定重启虚拟机吗？"},
			vmActionView{Name: "destroy", Label: "强制断电", Destructive: true, Confirm: "强制断电可能导致数据损坏，确定继续吗？"},
			vmActionView{Name: "suspend", Label: "挂起", Destructive: true, Confirm: "挂起会暂停虚拟机运行，确定继续吗？"},
			vmActionView{Name: "managed-save", Label: "休眠保存", Destructive: true, Confirm: "休眠会保存虚拟机内存并关闭虚拟机，确定继续吗？"},
		)
	case "paused":
		actions = append(actions,
			vmActionView{Name: "resume", Label: "恢复运行"},
			vmActionView{Name: "destroy", Label: "强制断电", Destructive: true, Confirm: "强制断电可能导致数据损坏，确定继续吗？"},
		)
	case "blocked", "shutdown", "pmsuspended":
		// ACPI shutdown cannot finish these states. The API already accepts
		// a confirmed destroy here; the detail page must offer the same
		// action instead of telling the operator to shut down first.
		actions = append(actions, vmActionView{Name: "destroy", Label: "强制断电", Destructive: true, Confirm: "强制断电可能导致数据损坏，确定继续吗？"})
	}
	if autostart == "enable" {
		actions = append(actions, vmActionView{Name: "autostart-off", Label: "取消开机自启", Destructive: true, Confirm: "确定取消开机自启吗？"})
	} else {
		actions = append(actions, vmActionView{Name: "autostart-on", Label: "设为开机自启"})
	}
	return actions
}

func vmStateLabel(state string) string {
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "running":
		return "运行中"
	case "paused":
		return "已挂起"
	case "shut off":
		return "已关机"
	case "shutdown":
		return "正在关机"
	case "crashed":
		return "崩溃"
	case "pmsuspended":
		return "电源管理挂起"
	default:
		value := strings.TrimSpace(state)
		if value == "" {
			return "未知"
		}
		return value
	}
}

func vmStoppedForDelete(state string) bool {
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "shut off", "crashed":
		return true
	default:
		return false
	}
}

func powerLifecycleAction(action string) bool {
	switch action {
	case "start", "shutdown", "reboot", "destroy", "suspend", "resume", "managed-save", "managed-start":
		return true
	default:
		return false
	}
}

func powerActionAllowed(action, state string) bool {
	state = strings.ToLower(strings.TrimSpace(state))
	switch action {
	case "start", "managed-start":
		// "shutdown" is libvirt's in-progress ACPI state, not "shut off".
		// Starting or restoring from managed save while the guest is still
		// stopping races the power transition, so both stay refused.
		return state == "shut off" || state == "crashed"
	case "shutdown":
		return state == "running"
	case "reboot", "suspend", "managed-save":
		return state == "running"
	case "resume":
		return state == "paused"
	case "destroy":
		return state == "running" || state == "paused" || state == "blocked" || state == "shutdown" || state == "crashed" || state == "pmsuspended"
	case "autostart-on", "autostart-off":
		return true
	default:
		return true
	}
}

func powerActionRejection(action, state string) string {
	label := action
	for _, item := range vmActions("admin", "running", "enable") {
		if item.Name == action {
			label = item.Label
		}
	}
	for _, item := range vmActions("admin", "paused", "enable") {
		if item.Name == action {
			label = item.Label
		}
	}
	for _, item := range vmActions("admin", "shut off", "enable") {
		if item.Name == action {
			label = item.Label
		}
	}
	return fmt.Sprintf("虚拟机当前状态为%s，不能执行%s", vmStateLabel(state), label)
}

func consoleAvailable(state string) bool {
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "running", "paused":
		return true
	default:
		return false
	}
}

func stoppedCaptureMessage(action string) string {
	return "虚拟机未运行，无法" + action + "。请先启动虚拟机。"
}

func consoleStateName(state string) string {
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "running":
		return "运行中"
	case "paused":
		return "已挂起"
	case "shut off":
		return "已关机"
	case "crashed":
		return "崩溃"
	case "pmsuspended":
		return "休眠"
	default:
		trimmed := strings.TrimSpace(state)
		if trimmed == "" {
			return "未知"
		}
		return trimmed
	}
}

func (s *Server) storagePage(w http.ResponseWriter, r *http.Request) {
	host, err := s.db.GetHost(r.Context(), r.PathValue("id"))
	if err != nil {
		s.hostLookupError(w, r, err)
		return
	}
	if !s.hostVisibleOrDeny(w, r, host.ID) {
		return
	}
	pools, err := s.libvirt.ListPools(r.Context(), host.ID)
	if hostDisabled(err) {
		s.renderHostDisabled(w, r)
		return
	}
	data := map[string]any{"Host": host, "Pools": pools, "SelectedPool": "", "PoolInfo": []kvRow{}, "Volumes": []libvirt.Volume{}, "ResizableVolumes": []libvirt.Volume{}}
	page := pageData{Title: "存储", Nav: "hosts", Data: data}
	if err != nil {
		s.logRequestError(r, "load storage pools", err)
		page.Flash, page.FlashType = "无法读取存储池，请检查主机连接或查看服务日志。", "error"
	}
	pool := r.URL.Query().Get("pool")
	if pool != "" && err == nil {
		if err := libvirt.ValidateName(pool); err != nil {
			s.renderError(w, r, http.StatusBadRequest, "存储池名称无效", err.Error())
			return
		}
		poolFound := false
		for _, available := range pools {
			if available.Name == pool {
				poolFound = true
				break
			}
		}
		if !poolFound {
			s.renderError(w, r, http.StatusNotFound, "存储池不存在", "指定的存储池不在当前主机的存储池清单中。")
			return
		}
		data["SelectedPool"] = pool
		info, infoErr := s.libvirt.PoolInfo(r.Context(), host.ID, pool)
		if infoErr != nil {
			s.logRequestError(r, "load storage pool info", infoErr)
			page.Flash, page.FlashType = "无法读取存储池信息，请查看服务日志。", "error"
		} else {
			data["PoolInfo"] = poolInfoRows(info)
		}
		volumes, volumeErr := s.libvirt.ListVolumes(r.Context(), host.ID, pool)
		if volumeErr != nil {
			s.logRequestError(r, "load storage volumes", volumeErr)
			page.Flash, page.FlashType = "无法读取存储卷，请查看服务日志。", "error"
		} else {
			data["Volumes"] = volumes
			resizable := make([]libvirt.Volume, 0, len(volumes))
			for _, volume := range volumes {
				name := strings.ToLower(volume.Name)
				if !strings.HasSuffix(name, ".iso") &&
					(strings.EqualFold(volume.Type, "file") || strings.EqualFold(volume.Type, "block")) {
					resizable = append(resizable, volume)
				}
			}
			data["ResizableVolumes"] = resizable
			usage, usageErr := s.volumeUsages(r.Context(), host.ID, volumes)
			if usageErr != nil {
				s.logRequestError(r, "load volume usage", usageErr)
				page.Flash, page.FlashType = "无法确认存储卷是否仍被虚拟机使用，未列出未引用卷。", "error"
				usage = map[string][]volumeUsage{}
				data["UsageUnknown"] = true
			}
			data["VolumeUsage"] = usage
			data["SharedVolumes"] = sharedVolumePaths(volumes, usage)
			data["Unreferenced"] = unreferencedVolumes(volumes, usage, data["UsageUnknown"] == true)
		}
	}
	otherPools := 0
	for _, available := range pools {
		if available.Name != pool {
			otherPools++
		}
	}
	data["HasOtherPools"] = otherPools > 0
	volumes, _ := data["Volumes"].([]libvirt.Volume)
	data["CapacityHints"] = poolCapacityHints(pools, volumes)
	s.render(w, r, "storage", page)
}

func (s *Server) networksPage(w http.ResponseWriter, r *http.Request) {
	host, err := s.db.GetHost(r.Context(), r.PathValue("id"))
	if err != nil {
		s.hostLookupError(w, r, err)
		return
	}
	if !s.hostVisibleOrDeny(w, r, host.ID) {
		return
	}
	networks, err := s.libvirt.ListNetworks(r.Context(), host.ID)
	if hostDisabled(err) {
		s.renderHostDisabled(w, r)
		return
	}
	pools, poolErr := s.db.ListIPPools(r.Context(), host.ID)
	if poolErr != nil {
		s.logRequestError(r, "load ip pools", poolErr)
	}
	allocations := map[string][]store.IPAllocation{}
	for _, pool := range pools {
		items, listErr := s.db.ListIPAllocations(r.Context(), pool.ID)
		if listErr == nil {
			allocations[pool.ID] = items
		}
	}
	var leaseText string
	leaseUnavailable := err != nil
	if err == nil {
		for _, network := range networks {
			if network.State != "active" && network.State != "running" {
				continue
			}
			result, leaseErr := s.libvirt.RunReadOnly(r.Context(), host.ID, []string{"net-dhcp-leases", network.Name}, 10*time.Second)
			if leaseErr != nil {
				leaseUnavailable = true
				s.logRequestError(r, "load dhcp leases", leaseErr)
				continue
			}
			leaseText += result.Output() + "\n"
		}
	}
	owners, macFailed := s.hostMACOwners(r, host.ID)
	page := pageData{Title: "网络", Nav: "hosts", Data: map[string]any{
		"Host": host, "Networks": networks, "IPPools": pools, "Allocations": allocations,
		"AddressUses": matchAddressUses(leaseText, pools, allocations), "LeasesUnavailable": leaseUnavailable,
		"DuplicateMACs": duplicateMACs(owners), "MACScanIncomplete": macFailed > 0,
		"NetworkReadFailed": err != nil,
	}}
	if err != nil {
		s.logRequestError(r, "load networks", err)
		page.Flash, page.FlashType = "无法读取虚拟网络，请检查主机连接或查看服务日志。下面不代表这台主机没有网络。", "error"
	}
	s.render(w, r, "networks", page)
}

type userRow struct {
	User store.User
	Self bool
}

func (s *Server) hostMACOwners(r *http.Request, hostID string) ([]macOwner, int) {
	domains, err := s.libvirt.ListDomains(r.Context(), hostID)
	if err != nil {
		return nil, 1
	}
	var owners []macOwner
	failed := 0
	for _, domain := range domains {
		output, err := s.libvirt.Interfaces(r.Context(), hostID, domain.Name)
		if err != nil {
			failed++
			continue
		}
		for _, nic := range parseNICChoices(output) {
			owners = append(owners, macOwner{VM: domain.Name, MAC: nic.MAC})
		}
	}
	return owners, failed
}

func (s *Server) usersPage(w http.ResponseWriter, r *http.Request) {
	page := parsePage(r.URL.Query().Get("page"))
	const pageSize = 50
	users, err := s.db.ListUsersPage(r.Context(), (page-1)*pageSize, pageSize+1)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	hasNext := len(users) > pageSize
	if hasNext {
		users = users[:pageSize]
	}
	sess, _ := sessionFrom(r.Context())
	rows := make([]userRow, 0, len(users))
	for _, user := range users {
		rows = append(rows, userRow{User: user, Self: user.ID == sess.User.ID})
	}
	nearlyFull := nearlyFullQuotas(users, func(userID string) (store.UserQuota, error) {
		return s.db.GetUserQuota(r.Context(), userID)
	}, func(userID string) (store.Usage, error) {
		return s.db.UserUsage(r.Context(), userID)
	})
	view := auth.PublicView{UserFilter: "(uid=%s)", Timeout: "5s"}
	if s.ldap != nil {
		view = s.ldap.View()
	}
	if !s.ldapFromEnv() {
		if stored, err := s.db.GetLDAPSettings(r.Context()); err == nil {
			view = auth.PublicView{Enabled: stored.Enabled, URL: stored.URL, BindDN: stored.BindDN, BindSecret: stored.HasSecret, BaseDN: stored.BaseDN, UserFilter: stored.UserFilter, StartTLS: stored.StartTLS, Timeout: stored.Timeout.String()}
		}
	}
	s.render(w, r, "users", pageData{Title: "用户", Nav: "users", Data: map[string]any{"Users": rows, "Page": page, "HasNext": hasNext, "LDAP": view, "LDAPEditable": !s.ldapFromEnv(), "Webhook": s.hooks != nil && s.hooks.Enabled(), "WebhookSigned": s.hooks != nil && s.hooks.Signed(), "NearlyFull": nearlyFull}})
}

func (s *Server) ldapFromEnv() bool {
	return strings.TrimSpace(os.Getenv("WVC_LDAP_ENABLED")) != "" || strings.TrimSpace(os.Getenv("WVC_LDAP_URL")) != "" || strings.TrimSpace(os.Getenv("WVC_LDAP_BASE_DN")) != "" || strings.TrimSpace(os.Getenv("WVC_LDAP_BIND_DN")) != "" || os.Getenv("WVC_LDAP_BIND_PASSWORD") != ""
}

func (s *Server) ldapSettings(w http.ResponseWriter, r *http.Request) {
	if s.ldapFromEnv() && r.Form.Get("intent") != "test" {
		s.redirectError(w, r, "/users", "目录登录由环境变量提供，页面不能保存。修改环境变量后重启服务。")
		return
	}
	current, err := s.db.GetLDAPSettings(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if r.Form.Get("intent") == "test" {
		if s.ldap == nil || !s.ldap.Enabled() {
			s.redirectError(w, r, "/users", "目录登录未启用，不能测试连接。")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), current.Timeout+time.Second)
		defer cancel()
		if err := s.ldap.TestServiceBind(ctx); err != nil {
			sess, _ := sessionFrom(r.Context())
			s.audit.Record(r.Context(), store.Audit{ActorID: sess.User.ID, ActorName: sess.User.Username, Action: "auth.ldap_test", RemoteIP: s.clientIP(r), Detail: map[string]any{"ok": false}})
			message := ldapPublicError(err)
			if strings.Contains(err.Error(), "未配置服务账号") {
				message = "目录已连通，但没有服务账号，已跳过绑定"
			} else {
				message = "目录连接失败：" + message
			}
			s.redirectError(w, r, "/users", message)
			return
		}
		sess, _ := sessionFrom(r.Context())
		s.audit.Record(r.Context(), store.Audit{ActorID: sess.User.ID, ActorName: sess.User.Username, Action: "auth.ldap_test", RemoteIP: s.clientIP(r), Detail: map[string]any{"ok": true}})
		http.Redirect(w, r, flashURL("/users", "目录连接成功", "ok"), http.StatusSeeOther)
		return
	}
	cfg := auth.LDAPConfig{
		Enabled:    r.Form.Get("enabled") == "1",
		URL:        strings.TrimSpace(r.Form.Get("url")),
		BindDN:     strings.TrimSpace(r.Form.Get("bind_dn")),
		BaseDN:     strings.TrimSpace(r.Form.Get("base_dn")),
		UserFilter: strings.TrimSpace(r.Form.Get("user_filter")),
		StartTLS:   r.Form.Get("starttls") == "1",
		Timeout:    current.Timeout,
	}
	if raw := strings.TrimSpace(r.Form.Get("timeout")); raw != "" {
		parsed, err := time.ParseDuration(raw)
		if err != nil || parsed < time.Second || parsed > 30*time.Second {
			s.redirectError(w, r, "/users", "超时需要写成 1s 到 30s")
			return
		}
		cfg.Timeout = parsed
	}
	if secret := r.Form.Get("bind_password"); secret != "" {
		if len(secret) > 4096 {
			s.redirectError(w, r, "/users", "服务账号密码过长")
			return
		}
		cfg.BindPassword = secret
	} else {
		cfg.BindPassword = current.BindPassword
	}
	if err := validateLDAPSettings(cfg); err != nil {
		s.redirectError(w, r, "/users", err.Error())
		return
	}
	next, err := auth.NewLDAPAuthenticator(cfg)
	if err != nil {
		s.redirectError(w, r, "/users", err.Error())
		return
	}
	if err := s.db.SaveLDAPSettings(r.Context(), store.LDAPSettings{
		Enabled: cfg.Enabled, URL: cfg.URL, BindDN: cfg.BindDN, BindPassword: cfg.BindPassword,
		BaseDN: cfg.BaseDN, UserFilter: cfg.UserFilter, StartTLS: cfg.StartTLS, Timeout: cfg.Timeout,
	}); err != nil {
		s.serverError(w, r, err)
		return
	}
	s.ldap = next
	sess, _ := sessionFrom(r.Context())
	s.audit.Record(r.Context(), store.Audit{ActorID: sess.User.ID, ActorName: sess.User.Username, Action: "auth.ldap_settings", RemoteIP: s.clientIP(r), Detail: map[string]any{"enabled": cfg.Enabled, "url": cfg.URL}})
	http.Redirect(w, r, flashURL("/users", "目录设置已保存", "ok"), http.StatusSeeOther)
}

func validateLDAPSettings(cfg auth.LDAPConfig) error {
	if !cfg.Enabled && cfg.URL == "" && cfg.BaseDN == "" && cfg.BindDN == "" && cfg.BindPassword == "" {
		return nil
	}
	if cfg.URL == "" {
		return fmt.Errorf("目录地址必须是不含账号的 ldap 或 ldaps 地址")
	}
	parsed, err := url.Parse(cfg.URL)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "ldap" && parsed.Scheme != "ldaps") || parsed.User != nil {
		return fmt.Errorf("目录地址必须是不含账号的 ldap 或 ldaps 地址")
	}
	host := parsed.Hostname()
	if host != "127.0.0.1" && host != "::1" && host != "localhost" {
		return fmt.Errorf("页面只接受本机目录地址。其它地址请用环境变量配置")
	}
	if cfg.Enabled && (cfg.BaseDN == "" || !strings.Contains(cfg.UserFilter, "%s") || strings.Count(cfg.UserFilter, "%") != 1) {
		return fmt.Errorf("启用时必须填写 Base DN，且过滤器只能包含一个 %%s")
	}
	return nil
}

func ldapPublicError(err error) string {
	if err == nil {
		return "目录连接失败"
	}
	message := err.Error()
	switch {
	case strings.Contains(message, "连接 LDAP 失败"):
		return "无法连接到目录服务器"
	case strings.Contains(message, "StartTLS"):
		return "StartTLS 失败"
	case strings.Contains(message, "服务账号绑定失败"):
		return "服务账号绑定失败"
	case strings.Contains(message, "未配置服务账号"):
		return "未配置服务账号，已跳过绑定"
	default:
		return "目录连接失败"
	}
}

func (s *Server) userNewPage(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, "user_form", pageData{Title: "新建用户", Nav: "users"})
}

var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9_.-]{3,64}$`)

func (s *Server) userCreate(w http.ResponseWriter, r *http.Request) {
	username := strings.TrimSpace(r.Form.Get("username"))
	role := r.Form.Get("role")
	if !usernamePattern.MatchString(username) {
		s.redirectError(w, r, "/users/new", "用户名只能包含字母、数字、下划线、点和横线，长度 3-64")
		return
	}
	if !validRole(role) {
		s.redirectError(w, r, "/users/new", "角色无效")
		return
	}
	password := r.Form.Get("password")
	if err := validateNewPassword(password); err != nil {
		s.redirectError(w, r, "/users/new", "密码至少需要 10 个字符")
		return
	}
	hash, err := auth.HashPasswordContext(r.Context(), password)
	if err != nil {
		s.logRequestError(r, "hash new user password", err)
		s.redirectError(w, r, "/users/new", "无法创建用户，请稍后重试")
		return
	}
	user := store.User{ID: id.New("user"), Username: username, PasswordHash: hash, Role: role}
	if err := s.db.CreateUser(r.Context(), user); err != nil {
		if store.IsUniqueViolation(err) {
			s.redirectError(w, r, "/users/new", "用户名已存在")
			return
		}
		s.serverError(w, r, err)
		return
	}
	sess, _ := sessionFrom(r.Context())
	s.audit.Record(r.Context(), store.Audit{ActorID: sess.User.ID, ActorName: sess.User.Username, Action: "user.create", RemoteIP: s.clientIP(r), Detail: map[string]any{"username": username, "role": role}})
	http.Redirect(w, r, flashURL("/users", "用户已创建", "ok"), http.StatusSeeOther)
}

func (s *Server) userRole(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFrom(r.Context())
	targetID := r.PathValue("id")
	if store.IsSystemUserID(targetID) {
		s.redirectError(w, r, "/users", "系统 API 账号由服务配置管理，不能在页面修改")
		return
	}
	if targetID == sess.User.ID {
		s.redirectError(w, r, "/users", "不能修改自己的角色")
		return
	}
	role := r.Form.Get("role")
	if !validRole(role) {
		s.redirectError(w, r, "/users", "角色无效")
		return
	}
	target, err := s.db.GetUserByID(r.Context(), targetID)
	if err != nil {
		s.userLookupError(w, r, err)
		return
	}
	if err := s.db.UpdateUserRole(r.Context(), targetID, role); err != nil {
		if errors.Is(err, store.ErrLastAdmin) {
			s.redirectError(w, r, "/users", err.Error())
			return
		}
		s.serverError(w, r, err)
		return
	}
	s.audit.Record(r.Context(), store.Audit{ActorID: sess.User.ID, ActorName: sess.User.Username, Action: "user.role", RemoteIP: s.clientIP(r), Detail: map[string]any{"username": target.Username, "role": role}})
	http.Redirect(w, r, flashURL("/users", "角色已更新", "ok"), http.StatusSeeOther)
}

func (s *Server) userDisabled(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFrom(r.Context())
	targetID := r.PathValue("id")
	if store.IsSystemUserID(targetID) {
		s.redirectError(w, r, "/users", "系统 API 账号由服务配置管理，不能在页面修改")
		return
	}
	if targetID == sess.User.ID {
		s.redirectError(w, r, "/users", "不能禁用当前账号")
		return
	}
	disabled := r.Form.Get("disabled") == "1"
	target, err := s.db.GetUserByID(r.Context(), targetID)
	if err != nil {
		s.userLookupError(w, r, err)
		return
	}
	if err := s.db.SetUserDisabled(r.Context(), targetID, disabled); err != nil {
		if errors.Is(err, store.ErrLastAdmin) {
			s.redirectError(w, r, "/users", err.Error())
			return
		}
		s.serverError(w, r, err)
		return
	}
	s.audit.Record(r.Context(), store.Audit{ActorID: sess.User.ID, ActorName: sess.User.Username, Action: "user.disabled", RemoteIP: s.clientIP(r), Detail: map[string]any{"username": target.Username, "disabled": disabled}})
	http.Redirect(w, r, flashURL("/users", "账号状态已更新", "ok"), http.StatusSeeOther)
}

func (s *Server) userDelete(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFrom(r.Context())
	targetID := r.PathValue("id")
	if store.IsSystemUserID(targetID) {
		s.redirectError(w, r, "/users", "系统 API 账号由服务配置管理，不能在页面删除")
		return
	}
	target, err := s.db.GetUserByID(r.Context(), targetID)
	if err != nil {
		s.userLookupError(w, r, err)
		return
	}
	admins, err := s.db.CountAdmins(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	lastEnabledAdmin := target.Role == "admin" && !target.Disabled && admins <= 1
	if !userDeleteAllowed(sess.User.ID, target.ID, target.Role, lastEnabledAdmin) {
		s.redirectError(w, r, "/users", "不能删除当前账号或最后一个管理员")
		return
	}
	if err := s.db.DeleteUser(r.Context(), target.ID); err != nil {
		if errors.Is(err, store.ErrLastAdmin) {
			s.redirectError(w, r, "/users", "不能删除当前账号或最后一个管理员")
			return
		}
		s.serverError(w, r, err)
		return
	}
	s.audit.Record(r.Context(), store.Audit{ActorID: sess.User.ID, ActorName: sess.User.Username, Action: "user.deleted", RemoteIP: s.clientIP(r), Detail: map[string]any{"username": target.Username}})
	http.Redirect(w, r, flashURL("/users", "用户已删除", "ok"), http.StatusSeeOther)
}

func (s *Server) userAccessPage(w http.ResponseWriter, r *http.Request) {
	if store.IsSystemUserID(r.PathValue("id")) {
		s.redirectError(w, r, "/users", "系统 API 账号不支持桌面授权")
		return
	}
	target, err := s.db.GetUserByID(r.Context(), r.PathValue("id"))
	if err != nil {
		s.userLookupError(w, r, err)
		return
	}
	hosts, err := s.db.ListHosts(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	access, err := s.db.ListVMAccess(r.Context(), target.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	hostAccess, err := s.db.ListHostAccess(r.Context(), target.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	quota, _ := s.db.GetUserQuota(r.Context(), target.ID)
	usage, _ := s.db.UserUsage(r.Context(), target.ID)
	s.render(w, r, "user_access", pageData{Title: "授权 · " + target.Username, Nav: "users", Data: map[string]any{
		"Target": target, "Hosts": hosts, "Access": access, "HostAccess": hostAccess, "Quota": quota, "Usage": usage,
	}})
}

func (s *Server) userAccessUpdate(w http.ResponseWriter, r *http.Request) {
	if store.IsSystemUserID(r.PathValue("id")) {
		s.redirectError(w, r, "/users", "系统 API 账号不支持桌面授权")
		return
	}
	target, err := s.db.GetUserByID(r.Context(), r.PathValue("id"))
	if err != nil {
		s.userLookupError(w, r, err)
		return
	}
	hostID := strings.TrimSpace(r.Form.Get("host_id"))
	vmName := strings.TrimSpace(r.Form.Get("vm_name"))
	action := r.Form.Get("action")
	if action == "grant_host" || action == "revoke_host" {
		if target.Role == "admin" {
			s.redirectError(w, r, "/users/"+target.ID+"/access", "管理员始终可以访问全部主机")
			return
		}
		if _, err := s.db.GetHost(r.Context(), hostID); err != nil {
			s.redirectError(w, r, "/users/"+target.ID+"/access", "主机不存在")
			return
		}
		if action == "grant_host" {
			err = s.db.GrantHostAccess(r.Context(), target.ID, hostID)
		} else {
			err = s.db.RevokeHostAccess(r.Context(), target.ID, hostID)
		}
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		sess, _ := sessionFrom(r.Context())
		s.audit.Record(r.Context(), store.Audit{ActorID: sess.User.ID, ActorName: sess.User.Username, Action: "user.host_access." + action, RemoteIP: s.clientIP(r), HostID: hostID, Detail: map[string]any{"user_id": target.ID}})
		http.Redirect(w, r, flashURL("/users/"+target.ID+"/access", "主机授权已更新", "ok"), http.StatusSeeOther)
		return
	}
	if target.Role != "desktop" {
		s.redirectError(w, r, "/users/"+target.ID+"/access", "只有桌面用户可以分配虚拟机控制台")
		return
	}
	if _, err := s.db.GetHost(r.Context(), hostID); err != nil {
		s.redirectError(w, r, "/users/"+target.ID+"/access", "主机不存在")
		return
	}
	if err := libvirt.ValidateName(vmName); err != nil {
		s.redirectError(w, r, "/users/"+target.ID+"/access", "虚拟机名称无效")
		return
	}
	switch action {
	case "grant":
		err = s.db.GrantVMAccess(r.Context(), target.ID, hostID, vmName)
	case "revoke":
		err = s.db.RevokeVMAccess(r.Context(), target.ID, hostID, vmName)
	default:
		s.redirectError(w, r, "/users/"+target.ID+"/access", "未知授权操作")
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	sess, _ := sessionFrom(r.Context())
	s.audit.Record(r.Context(), store.Audit{ActorID: sess.User.ID, ActorName: sess.User.Username, Action: "user.vm_access." + action, RemoteIP: s.clientIP(r), HostID: hostID, VMName: vmName, Detail: map[string]any{"user_id": target.ID}})
	http.Redirect(w, r, flashURL("/users/"+target.ID+"/access", "桌面授权已更新", "ok"), http.StatusSeeOther)
}

func (s *Server) userPassword(w http.ResponseWriter, r *http.Request) {
	if store.IsSystemUserID(r.PathValue("id")) {
		s.redirectError(w, r, "/users", "系统 API 账号不设置登录密码")
		return
	}
	target, err := s.db.GetUserByID(r.Context(), r.PathValue("id"))
	if err != nil {
		s.userLookupError(w, r, err)
		return
	}
	password := r.Form.Get("password")
	if err := validateNewPassword(password); err != nil {
		s.redirectError(w, r, "/users", err.Error())
		return
	}
	hash, err := auth.HashPasswordContext(r.Context(), password)
	if err != nil {
		s.logRequestError(r, "hash reset password", err)
		s.redirectError(w, r, "/users", "无法重置密码，请稍后重试")
		return
	}
	if err := s.db.SetPassword(r.Context(), target.ID, hash); err != nil {
		s.serverError(w, r, err)
		return
	}
	sess, _ := sessionFrom(r.Context())
	s.audit.Record(r.Context(), store.Audit{ActorID: sess.User.ID, ActorName: sess.User.Username, Action: "user.password_reset", RemoteIP: s.clientIP(r), Detail: map[string]any{"username": target.Username}})
	if target.ID == sess.User.ID {
		s.clearSessionCookies(w)
		http.Redirect(w, r, flashURL("/login", "密码已重置，请重新登录", "ok"), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, flashURL("/users", "密码已重置，目标用户的会话和 API 令牌已失效", "ok"), http.StatusSeeOther)
}

func (s *Server) accountPasswordPage(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, "account_password", pageData{Title: "修改密码", Nav: "account"})
}

func (s *Server) accountPassword(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFrom(r.Context())
	current := r.Form.Get("current_password")
	password := r.Form.Get("new_password")
	confirm := r.Form.Get("confirm_password")
	if len(current) > 4096 || len(password) > 4096 || len(confirm) > 4096 {
		s.redirectError(w, r, "/account/password", "密码过长")
		return
	}
	if password != confirm {
		s.redirectError(w, r, "/account/password", "两次输入的新密码不一致")
		return
	}
	if err := validateNewPassword(password); err != nil {
		s.redirectError(w, r, "/account/password", "密码至少需要 10 个字符")
		return
	}
	user, err := s.db.GetUserByID(r.Context(), sess.User.ID)
	if err != nil {
		s.userLookupError(w, r, err)
		return
	}
	keys := reauthKeys(s.clientIP(r), user.ID)
	allowed, err := s.reserveLoginAttempt(r, keys)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if !allowed {
		s.renderError(w, r, http.StatusTooManyRequests, "修改失败", "密码验证次数过多，请稍后再试。")
		return
	}
	if !auth.VerifyPasswordContext(r.Context(), current, user.PasswordHash) {
		s.audit.Record(r.Context(), store.Audit{ActorID: user.ID, ActorName: user.Username,
			Action: "account.password_change_failed", RemoteIP: s.clientIP(r)})
		s.redirectError(w, r, "/account/password", "当前密码不正确")
		return
	}
	hash, err := auth.HashPasswordContext(r.Context(), password)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if err := s.db.SetPassword(r.Context(), user.ID, hash); err != nil {
		s.serverError(w, r, err)
		return
	}
	s.completeLoginAttempt(keys)
	s.audit.Record(r.Context(), store.Audit{ActorID: user.ID, ActorName: user.Username,
		Action: "account.password_change", RemoteIP: s.clientIP(r)})
	s.clearSessionCookies(w)
	http.Redirect(w, r, flashURL("/login", "密码已修改，会话和 API 令牌已失效，请重新登录", "ok"), http.StatusSeeOther)
}

func (s *Server) auditPage(w http.ResponseWriter, r *http.Request) {
	filter, ok := s.auditFilter(w, r)
	if !ok {
		return
	}
	visible, err := s.auditVisibleHosts(r)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if visible != nil {
		if filter.HostID != "" && !auditHostVisible(filter.HostID, visible) {
			s.renderError(w, r, http.StatusForbidden, "权限不足", "当前账号没有该主机的授权。")
			return
		}
		filter.VisibleHostIDs = visible
	}
	page := parsePage(r.URL.Query().Get("page"))
	const pageSize = 100
	audits, err := s.db.SearchAuditPage(r.Context(), filter, pageSize+1, (page-1)*pageSize)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	hasNext := len(audits) > pageSize
	if hasNext {
		audits = audits[:pageSize]
	}
	hosts, hostErr := s.db.ListHosts(r.Context())
	hostNames := map[string]string{}
	if hostErr == nil {
		for _, host := range hosts {
			if visible != nil && !auditHostVisible(host.ID, visible) {
				continue
			}
			hostNames[host.ID] = host.Name
		}
	}
	actions, err := s.db.ListVisibleAuditActions(r.Context(), filter.VisibleHostIDs)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	actors, err := s.db.ListVisibleAuditActors(r.Context(), filter.VisibleHostIDs)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	data := auditPageData{Audits: audits, HostNames: hostNames, Actions: actions, Actors: actors, Page: page, HasNext: hasNext,
		Query: filter.Query, Action: filter.Action, Actor: filter.Actor, HostID: filter.HostID, VMName: filter.VMName,
		Filtered: auditFilterActive(filter), ExportURL: auditURL("/audit/export", filter, 0)}
	if !filter.Since.IsZero() {
		data.Since = filter.Since.Format("2006-01-02")
	}
	if !filter.Until.IsZero() {
		data.Until = filter.Until.Add(-24 * time.Hour).Format("2006-01-02")
	}
	if page > 1 {
		data.PrevURL = auditURL("/audit", filter, page-1)
	}
	if hasNext {
		data.NextURL = auditURL("/audit", filter, page+1)
	}
	s.render(w, r, "audit", pageData{Title: "审计", Nav: "audit", Data: data})
}

func (s *Server) auditExport(w http.ResponseWriter, r *http.Request) {
	filter, ok := s.auditFilter(w, r)
	if !ok {
		return
	}
	visible, err := s.auditVisibleHosts(r)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if visible != nil {
		if filter.HostID != "" && !auditHostVisible(filter.HostID, visible) {
			s.renderError(w, r, http.StatusForbidden, "权限不足", "当前账号没有该主机的授权。")
			return
		}
		filter.VisibleHostIDs = visible
	}
	audits, err := s.db.SearchAuditPage(r.Context(), filter, 500, 0)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	hosts, hostErr := s.db.ListHosts(r.Context())
	hostNames := map[string]string{}
	if hostErr == nil {
		for _, host := range hosts {
			hostNames[host.ID] = host.Name
		}
	}
	sess, _ := sessionFrom(r.Context())
	s.audit.Record(r.Context(), store.Audit{ActorID: sess.User.ID, ActorName: sess.User.Username,
		Action: "audit.export", RemoteIP: s.clientIP(r), Detail: map[string]any{"rows": len(audits), "query": filter.Query, "action_filter": filter.Action, "actor_filter": filter.Actor}})
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="audit.csv"`)
	_, _ = w.Write([]byte{0xef, 0xbb, 0xbf})
	writer := csv.NewWriter(w)
	_ = writer.Write([]string{"时间", "操作", "操作代码", "操作人", "主机/VM", "来源 IP", "详情"})
	for _, entry := range audits {
		host := hostNames[entry.HostID]
		if host == "" {
			host = entry.HostID
		}
		if entry.VMName != "" {
			host += " / " + entry.VMName
		}
		_ = writer.Write([]string{entry.CreatedAt.Local().Format("2006-01-02 15:04:05"), auditActionName(entry.Action),
			entry.Action, csvSafeCell(entry.ActorName), csvSafeCell(host), csvSafeCell(entry.RemoteIP), csvSafeCell(auditDetailText(entry.Detail))})
	}
	writer.Flush()
}

// auditVisibleHosts returns nil when the caller may see every host. A
// non-nil slice, including an empty one, is the exact host set that audit
// rows may name. Rows with no host stay visible because they are account
// events rather than another host's activity.
func (s *Server) auditVisibleHosts(r *http.Request) ([]string, error) {
	sess, _ := sessionFrom(r.Context())
	if sess.User.Role == "admin" || strings.HasPrefix(sess.User.ID, store.SystemUserIDPrefix) {
		return nil, nil
	}
	granted, err := s.db.ListHostAccess(r.Context(), sess.User.ID)
	if err != nil {
		return nil, err
	}
	if len(granted) == 0 {
		return nil, nil
	}
	ids := make([]string, 0, len(granted))
	for _, item := range granted {
		ids = append(ids, item.HostID)
	}
	return ids, nil
}

func auditHostVisible(hostID string, visible []string) bool {
	for _, id := range visible {
		if id == hostID {
			return true
		}
	}
	return false
}

func (s *Server) auditFilter(w http.ResponseWriter, r *http.Request) (store.AuditFilter, bool) {
	filter := store.AuditFilter{Query: strings.TrimSpace(r.URL.Query().Get("q")), Action: strings.TrimSpace(r.URL.Query().Get("action")), Actor: strings.TrimSpace(r.URL.Query().Get("actor")), HostID: strings.TrimSpace(r.URL.Query().Get("host")), VMName: strings.TrimSpace(r.URL.Query().Get("vm"))}
	if utf8.RuneCountInString(filter.Query) > 200 || utf8.RuneCountInString(filter.Action) > 200 || utf8.RuneCountInString(filter.Actor) > 200 || utf8.RuneCountInString(filter.VMName) > 200 {
		s.renderError(w, r, http.StatusBadRequest, "筛选条件无效", "搜索词和筛选不能超过 200 个字符。")
		return store.AuditFilter{}, false
	}
	var err error
	if filter.Since, err = auditDate(r.URL.Query().Get("since")); err != nil {
		s.renderError(w, r, http.StatusBadRequest, "时间范围无效", "开始日期格式应为 YYYY-MM-DD。")
		return store.AuditFilter{}, false
	}
	if filter.Until, err = auditDate(r.URL.Query().Get("until")); err != nil {
		s.renderError(w, r, http.StatusBadRequest, "时间范围无效", "结束日期格式应为 YYYY-MM-DD。")
		return store.AuditFilter{}, false
	}
	if !filter.Until.IsZero() {
		filter.Until = filter.Until.Add(24 * time.Hour)
	}
	if !filter.Since.IsZero() && !filter.Until.IsZero() && !filter.Until.After(filter.Since) {
		s.renderError(w, r, http.StatusBadRequest, "时间范围无效", "结束日期不能早于开始日期。")
		return store.AuditFilter{}, false
	}
	return filter, true
}

func auditFilterActive(filter store.AuditFilter) bool {
	return filter.Query != "" || filter.Action != "" || filter.Actor != "" || filter.HostID != "" || filter.VMName != "" || !filter.Since.IsZero() || !filter.Until.IsZero()
}

func auditDate(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, nil
	}
	parsed, err := time.ParseInLocation("2006-01-02", value, time.Local)
	if err != nil {
		return time.Time{}, err
	}
	return parsed, nil
}

func auditURL(path string, filter store.AuditFilter, page int) string {
	query := url.Values{}
	if filter.Query != "" {
		query.Set("q", filter.Query)
	}
	if filter.Action != "" {
		query.Set("action", filter.Action)
	}
	if filter.Actor != "" {
		query.Set("actor", filter.Actor)
	}
	if filter.HostID != "" {
		query.Set("host", filter.HostID)
	}
	if filter.VMName != "" {
		query.Set("vm", filter.VMName)
	}
	if !filter.Since.IsZero() {
		query.Set("since", filter.Since.Format("2006-01-02"))
	}
	if !filter.Until.IsZero() {
		query.Set("until", filter.Until.Add(-24*time.Hour).Format("2006-01-02"))
	}
	if page > 0 {
		query.Set("page", strconv.Itoa(page))
	}
	if encoded := query.Encode(); encoded != "" {
		return path + "?" + encoded
	}
	return path
}

func csvSafeCell(value string) string {
	value = strings.TrimLeft(value, " "+"\t"+"\r"+"\n")
	if value == "" {
		return value
	}
	switch value[0] {
	case '=', '+', '-', '@':
		return "'" + value
	default:
		return value
	}
}

func (s *Server) hostLookupError(w http.ResponseWriter, r *http.Request, err error) {
	if store.IsNotFound(err) {
		s.renderError(w, r, http.StatusNotFound, "主机不存在", "该主机配置不存在或已删除。")
		return
	}
	s.serverError(w, r, err)
}

func (s *Server) userLookupError(w http.ResponseWriter, r *http.Request, err error) {
	if store.IsNotFound(err) {
		s.renderError(w, r, http.StatusNotFound, "用户不存在", "该用户不存在或已删除。")
		return
	}
	s.serverError(w, r, err)
}

func (s *Server) redirectError(w http.ResponseWriter, r *http.Request, path, message string) {
	http.Redirect(w, r, flashURL(path, message, "error"), http.StatusSeeOther)
}

func redactURI(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return "[未配置]"
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "[无效 URI]"
	}
	user := ""
	if u.User != nil && u.User.Username() != "" {
		user = u.User.Username() + "@"
	}
	host := u.Host
	path := u.EscapedPath()
	if host == "" {
		return u.Scheme + "://" + path
	}
	return u.Scheme + "://" + user + host + path
}

func validateDisplayText(value string, maxRunes int, field string) error {
	if !utf8.ValidString(value) {
		return errors.New(field + "不是有效的 UTF-8 文本")
	}
	if utf8.RuneCountInString(value) > maxRunes {
		return fmt.Errorf("%s不能超过 %d 个字符", field, maxRunes)
	}
	for _, r := range value {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return fmt.Errorf("%s包含不可见控制字符", field)
		}
	}
	return nil
}

func validateNewPassword(password string) error {
	if !utf8.ValidString(password) {
		return errors.New("密码不是有效的 UTF-8 文本")
	}
	if len(password) > 4096 {
		return errors.New("密码过长")
	}
	if utf8.RuneCountInString(password) < 10 {
		return errors.New("密码至少需要 10 个字符")
	}
	return nil
}

func parsePage(raw string) int {
	page, err := strconv.Atoi(raw)
	if err != nil || page < 1 {
		return 1
	}
	if page > 10000 {
		return 10000
	}
	return page
}

// poolInfoRows 把 virsh pool-info 的英文键名翻译成中文展示，
// 未知键名保持原样排在后面。
func poolInfoRows(info map[string]string) []kvRow {
	labels := map[string]string{
		"Name": "名称", "UUID": "UUID", "State": "状态", "Persistent": "持久",
		"Autostart": "自启动", "Capacity": "容量", "Allocation": "已分配", "Available": "可用",
	}
	order := []string{"Name", "State", "Capacity", "Allocation", "Available", "Autostart", "Persistent", "UUID"}
	rows := make([]kvRow, 0, len(info))
	seen := make(map[string]bool, len(info))
	for _, key := range order {
		value, ok := info[key]
		if !ok {
			continue
		}
		seen[key] = true
		switch key {
		case "State":
			value = poolStateName(value)
		case "Autostart", "Persistent":
			value = flagName(value)
		}
		rows = append(rows, kvRow{Key: labels[key], Value: value})
	}
	rest := make([]string, 0)
	for key := range info {
		if !seen[key] {
			rest = append(rest, key)
		}
	}
	sort.Strings(rest)
	for _, key := range rest {
		rows = append(rows, kvRow{Key: key, Value: info[key]})
	}
	return rows
}

func auditActionName(action string) string {
	labels := auditActionLabels()
	if label, ok := labels[action]; ok {
		return label
	}
	return action
}

func auditActionLabels() map[string]string {
	entries := []string{
		"auth.login", "登录成功",
		"auth.login_failed", "登录失败",
		"auth.logout", "退出登录",
		"auth.ldap_provision", "创建目录账号",
		"auth.ldap_settings", "保存目录设置",
		"auth.ldap_test", "测试目录连接",
		"auth.totp_enabled", "启用验证器",
		"auth.totp_disabled", "关闭验证器",
		"auth.totp_failed", "验证器校验失败",
		"auth.session_revoked", "吊销会话",
		"auth.token_created", "创建 API 令牌",
		"auth.token_revoked", "吊销 API 令牌",
		"authz.denied", "权限拒绝",
		"authz.csrf_failed", "表单校验失败",
		"host.create", "添加主机",
		"host.update", "修改主机",
		"host.delete", "删除主机配置",
		"image.deleted", "删除镜像",
		"ip_pool.deleted", "删除地址池",
		"user.create", "创建用户",
		"user.deleted", "删除用户",
		"user.role", "修改角色",
		"user.disabled", "修改账号状态",
		"user.password_reset", "重置登录密码",
		"user.quota", "修改资源配额",
		"user.host_access.grant_host", "授权主机",
		"user.host_access.revoke_host", "撤销主机授权",
		"user.vm_access.grant", "授权控制台",
		"user.vm_access.revoke", "撤销控制台授权",
		"account.password_change", "修改登录密码",
		"account.password_change_failed", "修改登录密码失败",
		"job.enqueue", "提交任务",
		"job.enqueue_deduped", "复用已有任务",
		"job.cancel", "取消任务",
		"job.finished", "任务完成",
		"job.recovered", "恢复失联任务",
		"console.open", "打开控制台",
		"console.close", "关闭控制台",
		"console.spice_open", "打开 SPICE 代理",
		"console.spice_close", "关闭 SPICE 代理",
		"console.spice_viewer", "下载 SPICE 连接文件",
		"console.password_view", "查看控制台密码",
		"cluster.policy", "修改集群策略",
		"cluster.protect", "修改虚拟机保护",
		"setup.defaults", "初始化默认资源",
		"backup.drill", "记录恢复演练",
		"bootstrap.admin_created", "创建初始管理员",
		"bootstrap.password_reset", "重置初始密码",
		"platform.export", "导出平台配置",
		"platform.restore_checked", "校验平台恢复",
		"audit.export", "导出审计日志",
	}
	labels := make(map[string]string, len(entries)/2)
	for i := 0; i+1 < len(entries); i += 2 {
		labels[entries[i]] = entries[i+1]
	}
	return labels
}

func auditDetailText(detail map[string]any) string {
	if len(detail) == 0 {
		return "—"
	}
	keys := make([]string, 0, len(detail))
	for key := range detail {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		value := detail[key]
		if auditDetailSensitive(key) {
			parts = append(parts, key+"=[已隐藏]")
			continue
		}
		if text, ok := value.(string); ok {
			parts = append(parts, key+"="+text)
			continue
		}
		encoded, err := json.Marshal(value)
		if err != nil {
			parts = append(parts, key+"=…")
			continue
		}
		parts = append(parts, key+"="+string(encoded))
	}
	return strings.Join(parts, ", ")
}

func auditDetailSensitive(key string) bool {
	key = strings.ToLower(key)
	for _, marker := range []string{"password", "passwd", "secret", "token", "credential", "private_key", "privatekey"} {
		if strings.Contains(key, marker) {
			return true
		}
	}
	return false
}

func validRole(role string) bool {
	return role == "admin" || role == "operator" || role == "desktop" || role == "viewer"
}

func (s *Server) vmScreenshot(w http.ResponseWriter, r *http.Request) {
	host, err := s.db.GetHost(r.Context(), r.PathValue("id"))
	if err != nil {
		s.hostLookupError(w, r, err)
		return
	}
	vmName := r.PathValue("vm")
	if err := libvirt.ValidateName(vmName); err != nil {
		http.Error(w, "虚拟机名称无效", http.StatusBadRequest)
		return
	}
	if !s.hostVisibleOrDeny(w, r, host.ID) {
		return
	}
	allowed, accessErr := s.canUseConsole(r, host.ID, vmName)
	if accessErr != nil {
		s.serverError(w, r, accessErr)
		return
	}
	if !allowed {
		http.Error(w, "当前账号没有该虚拟机的桌面授权", http.StatusForbidden)
		return
	}
	info, err := s.libvirt.DomainInfo(r.Context(), host.ID, vmName)
	if err != nil {
		s.logRequestError(r, "read screenshot VM state", err)
		http.Error(w, "无法读取虚拟机状态", http.StatusBadGateway)
		return
	}
	if !consoleAvailable(info["State"]) {
		http.Error(w, stoppedCaptureMessage("截图"), http.StatusConflict)
		return
	}
	data, err := s.libvirt.Screenshot(r.Context(), host.ID, vmName)
	if err != nil {
		s.logRequestError(r, "capture VM screenshot", err)
		http.Error(w, "无法获取虚拟机截图", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (s *Server) canUseConsole(r *http.Request, hostID, vmName string) (bool, error) {
	sess, _ := sessionFrom(r.Context())
	switch sess.User.Role {
	case "admin", "operator":
		return true, nil
	case "desktop":
		return s.db.UserCanAccessVM(r.Context(), sess.User.ID, hostID, vmName)
	default:
		return false, nil
	}
}

// domainsVisibleToSession applies the desktop assignment list to an API
// inventory. Other roles keep the host-level visibility already checked.
func (s *Server) domainsVisibleToSession(r *http.Request, hostID string, domains []libvirt.Domain) ([]libvirt.Domain, error) {
	sess, _ := sessionFrom(r.Context())
	if sess.User.Role != "desktop" {
		return domains, nil
	}
	access, err := s.db.ListVMAccess(r.Context(), sess.User.ID)
	if err != nil {
		return nil, err
	}
	return domainsWithVMAccess(hostID, domains, access), nil
}

func domainsWithVMAccess(hostID string, domains []libvirt.Domain, access []store.VMAccess) []libvirt.Domain {
	allowed := map[string]bool{}
	for _, item := range access {
		if item.HostID == hostID {
			allowed[item.VMName] = true
		}
	}
	filtered := make([]libvirt.Domain, 0, len(domains))
	for _, domain := range domains {
		if allowed[domain.Name] {
			filtered = append(filtered, domain)
		}
	}
	return filtered
}

func vmGrantCovers(hostID, vmName string, access []store.VMAccess) bool {
	assignedHost := false
	for _, item := range access {
		if item.HostID != hostID {
			continue
		}
		assignedHost = true
		if item.VMName == vmName {
			return true
		}
	}
	return !assignedHost
}

func (s *Server) vmVisibleOrDeny(w http.ResponseWriter, r *http.Request, hostID, vmName string) bool {
	sess, ok := sessionFrom(r.Context())
	if !ok || sess.User.Role == "admin" || strings.HasPrefix(sess.User.ID, store.SystemUserIDPrefix) {
		return true
	}
	access, err := s.db.ListVMAccess(r.Context(), sess.User.ID)
	if err != nil {
		s.serverError(w, r, err)
		return false
	}
	if vmGrantCovers(hostID, vmName, access) {
		return true
	}
	s.renderError(w, r, http.StatusForbidden, "权限不足", "当前账号没有该虚拟机的授权。")
	return false
}

func (s *Server) canReadVM(r *http.Request, hostID, vmName string) (bool, error) {
	if err := s.ensureHostVisible(r, hostID); err != nil {
		if errors.Is(err, errHostForbidden) {
			return false, nil
		}
		return false, err
	}
	sess, _ := sessionFrom(r.Context())
	switch sess.User.Role {
	case "admin", "operator", "viewer":
		return true, nil
	case "desktop":
		return s.db.UserCanAccessVM(r.Context(), sess.User.ID, hostID, vmName)
	default:
		return false, nil
	}
}

func (s *Server) apiHosts(w http.ResponseWriter, r *http.Request) {
	hosts, err := s.visibleHosts(r)
	if err != nil {
		s.logRequestError(r, "list API hosts", err)
		writeAPIError(w, r, http.StatusInternalServerError, "internal_error", "Could not list hosts")
		return
	}
	type item struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		Enabled bool   `json:"enabled"`
	}
	out := make([]item, 0, len(hosts))
	for _, host := range hosts {
		out = append(out, item{ID: host.ID, Name: host.Name, Enabled: host.Enabled})
	}
	writeJSON(w, http.StatusOK, map[string]any{"hosts": out})
}

func (s *Server) visibleHosts(r *http.Request) ([]store.Host, error) {
	hosts, err := s.db.ListHosts(r.Context())
	if err != nil {
		return nil, err
	}
	sess, _ := sessionFrom(r.Context())
	if sess.User.Role == "admin" || strings.HasPrefix(sess.User.ID, store.SystemUserIDPrefix) {
		return hosts, nil
	}
	granted, err := s.db.ListHostAccess(r.Context(), sess.User.ID)
	if err != nil {
		return nil, err
	}
	if len(granted) == 0 {
		return hosts, nil
	}
	allowed := map[string]bool{}
	for _, item := range granted {
		allowed[item.HostID] = true
	}
	filtered := hosts[:0]
	for _, host := range hosts {
		if allowed[host.ID] {
			filtered = append(filtered, host)
		}
	}
	return filtered, nil
}

func (s *Server) hostVisibleOrDeny(w http.ResponseWriter, r *http.Request, hostID string) bool {
	err := s.ensureHostVisible(r, hostID)
	if err == nil {
		return true
	}
	if errors.Is(err, errHostForbidden) {
		s.renderError(w, r, http.StatusForbidden, "权限不足", "当前账号没有该主机的授权。")
		return false
	}
	s.serverError(w, r, err)
	return false
}

func (s *Server) ensureHostVisible(r *http.Request, hostID string) error {
	sess, _ := sessionFrom(r.Context())
	if sess.User.Role == "admin" || strings.HasPrefix(sess.User.ID, store.SystemUserIDPrefix) {
		return nil
	}
	granted, err := s.db.ListHostAccess(r.Context(), sess.User.ID)
	if err != nil {
		return err
	}
	if hostGrantCovers(hostID, granted) {
		return nil
	}
	return errHostForbidden
}

func hostGrantCovers(hostID string, granted []store.HostAccess) bool {
	if len(granted) == 0 {
		return true
	}
	for _, item := range granted {
		if item.HostID == hostID {
			return true
		}
	}
	return false
}

// writeHiddenHostAPI answers a read when the caller cannot see the host.
// Denial uses the same 404 as a missing host so a scoped token cannot confirm
// that an unlisted host ID exists. A lookup failure stays an internal error.
func (s *Server) writeHiddenHostAPI(w http.ResponseWriter, r *http.Request, err error, action string) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, errHostForbidden) {
		writeAPIError(w, r, http.StatusNotFound, "host_not_found", "Host not found")
		return true
	}
	detail := "check API host visibility"
	if action != "" {
		detail += " for " + action
	}
	s.logRequestError(r, detail, err)
	writeAPIError(w, r, http.StatusInternalServerError, "internal_error", "Could not check host access")
	return true
}

func (s *Server) apiHostVMs(w http.ResponseWriter, r *http.Request) {
	host, err := s.db.GetHost(r.Context(), r.PathValue("id"))
	if err != nil {
		if store.IsNotFound(err) {
			writeAPIError(w, r, http.StatusNotFound, "host_not_found", "Host not found")
		} else {
			s.logRequestError(r, "load API host for VM list", err)
			writeAPIError(w, r, http.StatusInternalServerError, "internal_error", "Could not load the host")
		}
		return
	}
	if s.writeHiddenHostAPI(w, r, s.ensureHostVisible(r, host.ID), "VM list") {
		return
	}
	domains, err := s.libvirt.ListDomains(r.Context(), host.ID)
	if err != nil {
		if hostDisabled(err) {
			s.writeHostDisabledAPI(w, r)
			return
		}
		s.logRequestError(r, "list API host virtual machines", err)
		writeAPIError(w, r, http.StatusBadGateway, "libvirt_unavailable", "Could not query libvirt on the selected host")
		return
	}
	domains, err = s.domainsVisibleToSession(r, host.ID, domains)
	if err != nil {
		s.logRequestError(r, "filter API host virtual machines", err)
		writeAPIError(w, r, http.StatusInternalServerError, "internal_error", "Could not list virtual machines")
		return
	}
	vms := make([]apiVMSummary, 0, len(domains))
	for _, domain := range domains {
		vms = append(vms, apiVMSummaryFromDomain(domain))
	}
	writeJSON(w, http.StatusOK, map[string]any{"host_id": host.ID, "host_name": host.Name, "vms": vms})
}

func (s *Server) apiVM(w http.ResponseWriter, r *http.Request) {
	host, err := s.db.GetHost(r.Context(), r.PathValue("id"))
	if err != nil {
		if store.IsNotFound(err) {
			writeAPIError(w, r, http.StatusNotFound, "host_not_found", "Host not found")
		} else {
			s.logRequestError(r, "load API host for VM", err)
			writeAPIError(w, r, http.StatusInternalServerError, "internal_error", "Could not load the host")
		}
		return
	}
	name := r.PathValue("vm")
	if err := libvirt.ValidateName(name); err != nil {
		writeAPIError(w, r, http.StatusBadRequest, "invalid_vm_name", "Virtual machine name is invalid")
		return
	}
	allowed, accessErr := s.canReadVM(r, host.ID, name)
	if accessErr != nil || !allowed {
		if accessErr != nil {
			s.logRequestError(r, "check API VM access", accessErr)
		}
		writeAPIError(w, r, http.StatusForbidden, "forbidden", "The current API identity cannot access this virtual machine")
		return
	}
	detail, err := s.libvirt.Detail(r.Context(), host.ID, name, false)
	if err != nil {
		if errors.Is(err, libvirt.ErrDomainNotFound) {
			writeAPIError(w, r, http.StatusNotFound, "vm_not_found", "Virtual machine not found")
			return
		}
		if hostDisabled(err) {
			s.writeHostDisabledAPI(w, r)
			return
		}
		s.logRequestError(r, "read API virtual machine", err)
		writeAPIError(w, r, http.StatusBadGateway, "libvirt_unavailable", "Could not read the virtual machine from libvirt")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"host_id": host.ID, "host_name": host.Name,
		"vm": apiVMSummaryFromDomain(detail.Domain), "addresses": apiGuestAddresses(detail.Addresses), "info": detail.Info,
	})
}

func (s *Server) apiVMSnapshots(w http.ResponseWriter, r *http.Request) {
	host, err := s.db.GetHost(r.Context(), r.PathValue("id"))
	if err != nil {
		if store.IsNotFound(err) {
			writeAPIError(w, r, http.StatusNotFound, "host_not_found", "Host not found")
		} else {
			s.logRequestError(r, "load API host for snapshots", err)
			writeAPIError(w, r, http.StatusInternalServerError, "internal_error", "Could not load the host")
		}
		return
	}
	name := r.PathValue("vm")
	if err := libvirt.ValidateName(name); err != nil {
		writeAPIError(w, r, http.StatusBadRequest, "invalid_vm_name", "Virtual machine name is invalid")
		return
	}
	if s.writeHiddenHostAPI(w, r, s.ensureHostVisible(r, host.ID), "snapshots") {
		return
	}
	allowed, accessErr := s.canReadVM(r, host.ID, name)
	if accessErr != nil || !allowed {
		if accessErr != nil {
			s.logRequestError(r, "check API snapshot access", accessErr)
		}
		writeAPIError(w, r, http.StatusForbidden, "forbidden", "The current API identity cannot access this virtual machine")
		return
	}
	if _, err := s.libvirt.DomainInfo(r.Context(), host.ID, name); err != nil {
		if errors.Is(err, libvirt.ErrDomainNotFound) {
			writeAPIError(w, r, http.StatusNotFound, "vm_not_found", "Virtual machine not found")
			return
		}
		if hostDisabled(err) {
			s.writeHostDisabledAPI(w, r)
			return
		}
		s.logRequestError(r, "read API VM before snapshots", err)
		writeAPIError(w, r, http.StatusBadGateway, "libvirt_unavailable", "Could not read the virtual machine state")
		return
	}
	snapshots, err := s.libvirt.ListSnapshots(r.Context(), host.ID, name)
	if err != nil {
		s.logRequestError(r, "list API VM snapshots", err)
		writeAPIError(w, r, http.StatusBadGateway, "libvirt_unavailable", "Could not list virtual machine snapshots")
		return
	}
	type item struct {
		Name      string `json:"name"`
		CreatedAt string `json:"created_at,omitempty"`
		State     string `json:"state,omitempty"`
	}
	out := make([]item, 0, len(snapshots))
	for _, snapshot := range snapshots {
		out = append(out, item{Name: snapshot.Name, CreatedAt: snapshot.CreatedAt, State: snapshot.State})
	}
	writeJSON(w, http.StatusOK, map[string]any{"host_id": host.ID, "vm": name, "snapshots": out})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func dashboardVMViews(hostID string, stats []libvirt.DomainResourceStats) []dashboardVMLive {
	out := make([]dashboardVMLive, 0, len(stats))
	for _, item := range stats {
		usedKiB, ok := guestMemoryUsedKiB(item)
		usage := 0
		memory := "客户机未报告实际内存"
		if ok {
			usage = memoryUsagePercent(usedKiB, item.BalloonMaximum)
			memory = fmt.Sprintf("%d%% · 已用 %s / 总计 %s", usage, formatKiB(usedKiB), formatKiB(item.BalloonMaximum))
		}
		disk := "磁盘占用不可用"
		// qcow2 allocation can exceed virtual capacity by a small metadata
		// overhead. Capacity is still the meaningful virtual size. A shut-off
		// domain can report the sparse file's apparent length as physical, so
		// the allocated size is the file size that still matches qemu-img.
		fileBytes := item.BlockPhysical
		if item.State != "running" && item.BlockAllocation > 0 {
			fileBytes = item.BlockAllocation
		}
		if item.BlockCapacity > 0 {
			disk = fmt.Sprintf("虚拟容量 %s", formatBytes(item.BlockCapacity))
			if fileBytes > 0 {
				disk += fmt.Sprintf(" · 文件 %s", formatBytes(fileBytes))
			}
		}
		out = append(out, dashboardVMLive{HostID: hostID, Name: item.Name, State: item.State, CPU: "累计 " + formatCPUTime(item.CPUTimeNanos), Memory: memory, Disk: disk, Usage: usage, CPUTimeNanos: item.CPUTimeNanos, VCPUs: item.VCPUs, BlockReadBytes: item.BlockReadBytes, BlockWriteBytes: item.BlockWriteBytes, NetRxBytes: item.NetRxBytes, NetTxBytes: item.NetTxBytes})
	}
	return out
}

func memoryUsagePercent(current, maximum uint64) int {
	if maximum == 0 || current == 0 {
		return 0
	}
	if current >= maximum {
		return 100
	}
	return int(float64(current) * 100 / float64(maximum))
}

func (s *Server) apiResources(w http.ResponseWriter, r *http.Request) {
	hosts, err := s.visibleHosts(r)
	if err != nil {
		s.logRequestError(r, "list API resource hosts", err)
		writeAPIError(w, r, http.StatusInternalServerError, "internal_error", "Could not list resource data")
		return
	}
	sess, _ := sessionFrom(r.Context())
	var access []store.VMAccess
	if sess.User.Role == "desktop" {
		access, err = s.db.ListVMAccess(r.Context(), sess.User.ID)
		if err != nil {
			s.logRequestError(r, "load desktop resource access", err)
			writeAPIError(w, r, http.StatusInternalServerError, "internal_error", "Could not list resource data")
			return
		}
		hosts = hostsWithVMAccess(hosts, access)
	}
	live := s.dashboardLive(r.Context(), hosts)
	if sess.User.Role == "desktop" {
		live = dashboardLiveWithAccess(live, access)
	}
	writeJSON(w, http.StatusOK, map[string]any{"generated_at": time.Now().UTC().Format(time.RFC3339), "hosts": publicResourceHosts(live)})
}

// publicResourceHost is the resource snapshot the dashboard refreshes.
// It deliberately omits the stored host, whose exported fields include the
// encrypted libvirt URI.
type publicResourceHost struct {
	ID      string            `json:"id"`
	Name    string            `json:"name"`
	Warning string            `json:"warning,omitempty"`
	Domains []dashboardVMLive `json:"domains"`
}

func publicResourceHosts(live []dashboardHostLive) []publicResourceHost {
	out := make([]publicResourceHost, 0, len(live))
	for _, item := range live {
		domains := item.Domains
		if domains == nil {
			domains = []dashboardVMLive{}
		}
		out = append(out, publicResourceHost{ID: item.Host.ID, Name: item.Host.Name, Warning: item.Warning, Domains: domains})
	}
	return out
}

// hostsWithVMAccess keeps hosts that contain at least one VM assigned to the caller.
func hostsWithVMAccess(hosts []store.Host, access []store.VMAccess) []store.Host {
	allowed := map[string]bool{}
	for _, item := range access {
		allowed[item.HostID] = true
	}
	filtered := make([]store.Host, 0, len(hosts))
	for _, host := range hosts {
		if allowed[host.ID] {
			filtered = append(filtered, host)
		}
	}
	return filtered
}

func guestMemoryUsedKiB(item libvirt.DomainResourceStats) (uint64, bool) {
	// available-unused is the guest's own reading. RSS is host process
	// memory and is not a substitute when the guest did not report usage.
	if item.BalloonAvailable > 0 && item.BalloonUnused <= item.BalloonAvailable {
		return item.BalloonAvailable - item.BalloonUnused, true
	}
	return 0, false
}

// insertAfterInstallSource places options immediately after --import or the
// --cdrom path. The job policy accepts boot and TPM only in that position,
// before network and cloud-init.
func insertAfterInstallSource(args, extra []string) []string {
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--import":
			out := append([]string{}, args[:i+1]...)
			out = append(out, extra...)
			return append(out, args[i+1:]...)
		case "--cdrom":
			if i+1 < len(args) {
				out := append([]string{}, args[:i+2]...)
				out = append(out, extra...)
				return append(out, args[i+2:]...)
			}
		}
	}
	return append(append([]string{}, args...), extra...)
}

func knownCreateGraphics(value string) bool {
	switch value {
	case "", "vnc", "spice", "none":
		return true
	default:
		return false
	}
}

func (s *Server) createPlacement(r *http.Request) cluster.Decision {
	hosts, err := s.db.ListHosts(r.Context())
	if err != nil {
		return cluster.Decision{}
	}
	rows, err := s.db.ListHostHealth(r.Context())
	if err != nil {
		return cluster.Decision{}
	}
	health := map[string]store.HostHealth{}
	for _, item := range rows {
		health[item.HostID] = item
	}
	policy, err := s.db.ClusterPolicy(r.Context())
	if err != nil {
		policy.Policy = cluster.PolicyBalanced
	}
	return s.placeHosts(r, hosts, health, cluster.Request{Policy: policy.Policy})
}

func (s *Server) vmCreatePage(w http.ResponseWriter, r *http.Request) {
	host, err := s.db.GetHost(r.Context(), r.PathValue("id"))
	if err != nil {
		s.hostLookupError(w, r, err)
		return
	}
	if !s.hostVisibleOrDeny(w, r, host.ID) {
		return
	}
	if !host.Enabled {
		s.renderHostDisabled(w, r)
		return
	}
	networks, netErr := s.libvirt.ListNetworks(r.Context(), host.ID)
	if netErr != nil {
		s.logRequestError(r, "list networks for VM create", netErr)
	}
	active := make([]string, 0)
	inactive := make([]string, 0)
	for _, network := range networks {
		if network.Name == "" {
			continue
		}
		if network.State == "active" {
			active = append(active, network.Name)
		} else {
			inactive = append(inactive, network.Name)
		}
	}
	disks, _ := listImportableDisks(s.cfg.ImageDir)
	templates, _ := s.db.ListVMTemplates(r.Context())
	suggestion := s.createPlacement(r)
	s.render(w, r, "vm_create", pageData{Title: "创建虚拟机", Nav: "vms", Data: map[string]any{"Host": host, "Networks": active, "InactiveNetworks": inactive, "NetworkError": netErr != nil, "ISOs": listInstallISOs(s.cfg.ImageDir), "OSProfiles": osProfiles(), "Sizes": vmSizes(), "Disks": disks, "Templates": templates, "Suggestion": suggestion}})
}

func (s *Server) vmCreateNameTaken(ctx context.Context, hostID, name string) string {
	taken, err := s.cloneNameTaken(ctx, hostID, strings.TrimSpace(name))
	if err != nil {
		return "无法确认这个名称是否已被占用"
	}
	if taken {
		return "这个名称已经有虚拟机。请换一个名称。现有虚拟机和它的磁盘没有被修改。"
	}
	return ""
}

func (s *Server) vmCreate(w http.ResponseWriter, r *http.Request) {
	host, err := s.db.GetHost(r.Context(), r.PathValue("id"))
	if err != nil {
		s.hostLookupError(w, r, err)
		return
	}
	if !s.hostVisibleOrDeny(w, r, host.ID) {
		return
	}
	if host.Maintenance {
		s.redirectError(w, r, "/hosts/"+host.ID, "主机处于维护模式，已阻止新虚拟机部署")
		return
	}
	name := strings.TrimSpace(r.Form.Get("name"))
	profile, profileErr := osProfileByID(defaultForm(r, "os_profile", "generic"))
	if profileErr != nil {
		s.redirectError(w, r, "/hosts/"+host.ID+"/vms/new", profileErr.Error())
		return
	}
	size, sizeErr := vmSizeByID(defaultForm(r, "size", "medium"))
	if sizeErr != nil {
		s.redirectError(w, r, "/hosts/"+host.ID+"/vms/new", sizeErr.Error())
		return
	}
	vcpus := defaultForm(r, "vcpus", strconv.Itoa(size.VCPUs))
	memory := defaultForm(r, "memory", strconv.Itoa(size.MemoryGB))
	diskDefault := size.DiskGB
	if strings.TrimSpace(r.Form.Get("size")) == "" {
		diskDefault = profile.DiskGB
	}
	disk := defaultForm(r, "disk", strconv.Itoa(diskDefault))
	vcpuCount, cpuErr := strconv.Atoi(vcpus)
	sockets, socketErr := strconv.Atoi(defaultForm(r, "sockets", "1"))
	cores, coreErr := strconv.Atoi(defaultForm(r, "cores", strconv.Itoa(vcpuCount)))
	threads, threadErr := strconv.Atoi(defaultForm(r, "threads", "1"))
	if strings.TrimSpace(r.Form.Get("sockets")) == "" && strings.TrimSpace(r.Form.Get("cores")) == "" && strings.TrimSpace(r.Form.Get("threads")) == "" {
		cores = vcpuCount
	}
	memoryCount, memoryErr := strconv.Atoi(memory)
	diskCount, diskErr := strconv.Atoi(disk)
	if cpuErr != nil || socketErr != nil || coreErr != nil || threadErr != nil || memoryErr != nil || diskErr != nil {
		s.redirectError(w, r, "/hosts/"+host.ID+"/vms/new", "CPU、内存和磁盘容量必须是整数")
		return
	}
	network := strings.TrimSpace(r.Form.Get("network"))
	cdrom := strings.TrimSpace(r.Form.Get("cdrom"))
	cloud := cloudInitSpec{Hostname: strings.TrimSpace(r.Form.Get("hostname")), Username: strings.TrimSpace(r.Form.Get("cloud_user")), SSHKey: strings.TrimSpace(r.Form.Get("ssh_key")), Address: strings.TrimSpace(r.Form.Get("guest_address")), Gateway: strings.TrimSpace(r.Form.Get("guest_gateway")), DNS: strings.TrimSpace(r.Form.Get("guest_dns"))}
	topology, err := cpuTopologyArg(vcpuCount, sockets, cores, threads)
	if err != nil {
		s.redirectError(w, r, "/hosts/"+host.ID+"/vms/new", err.Error())
		return
	}
	cpu, err := cpuModelArg(defaultForm(r, "cpu_mode", "host-model"), strings.TrimSpace(r.Form.Get("cpu_model")), r.Form.Get("nested") == "yes")
	if err != nil {
		s.redirectError(w, r, "/hosts/"+host.ID+"/vms/new", err.Error())
		return
	}
	if strings.TrimSpace(r.Form.Get("disk_bus")) == "" {
		r.Form.Set("disk_bus", profile.DiskBus)
	}
	if strings.TrimSpace(r.Form.Get("firmware")) == "" {
		r.Form.Set("firmware", profile.Firmware)
	}
	if err := cloud.validate(); err != nil {
		s.redirectError(w, r, "/hosts/"+host.ID+"/vms/new", err.Error())
		return
	}
	video, videoErr := videoArg(strings.TrimSpace(r.Form.Get("video_model")), videoVRAM(r.Form.Get("video_vram")), strings.TrimSpace(r.Form.Get("graphics")))
	if videoErr != nil {
		s.redirectError(w, r, "/hosts/"+host.ID+"/vms/new", videoErr.Error())
		return
	}
	queues, _ := strconv.Atoi(defaultForm(r, "disk_queues", "1"))
	bus, busErr := diskBusArg(strings.TrimSpace(r.Form.Get("disk_bus")), queues)
	if busErr != nil {
		s.redirectError(w, r, "/hosts/"+host.ID+"/vms/new", busErr.Error())
		return
	}
	importDisk := strings.TrimSpace(r.Form.Get("import_disk"))
	if importDisk != "" && !validLibraryDisk(s.cfg.ImageDir, filepath.Join(s.cfg.ImageDir, filepath.Base(importDisk))) {
		s.redirectError(w, r, "/hosts/"+host.ID+"/vms/new", "只能导入镜像库中的磁盘")
		return
	}
	graphics := strings.TrimSpace(r.Form.Get("graphics"))
	boot, bootErr := firmwareBoot(defaultForm(r, "boot_order", "hd"), r.Form.Get("boot_menu"), strings.TrimSpace(r.Form.Get("firmware")), r.Form.Get("secure_boot"))
	if bootErr != nil {
		s.redirectError(w, r, "/hosts/"+host.ID+"/vms/new", bootErr.Error())
		return
	}
	if action := strings.TrimSpace(r.Form.Get("watchdog")); action != "" && !validWatchdogAction(action) {
		s.redirectError(w, r, "/hosts/"+host.ID+"/vms/new", "看门狗动作无效")
		return
	}
	args, err := s.vmCreateArgs(r.Context(), host.ID, name, vcpuCount, memoryCount, diskCount, network, cdrom, profile.Variant, cloud)
	if err != nil {
		s.redirectError(w, r, "/hosts/"+host.ID+"/vms/new", err.Error())
		return
	}
	if reason := s.vmCreateNameTaken(r.Context(), host.ID, name); reason != "" {
		s.redirectError(w, r, "/hosts/"+host.ID+"/vms/new", reason)
		return
	}
	if importDisk != "" {
		format := "qcow2"
		lower := strings.ToLower(importDisk)
		switch {
		case strings.HasSuffix(lower, ".raw"):
			format = "raw"
		case strings.HasSuffix(lower, ".vmdk"):
			format = "vmdk"
		}
		for i := range args {
			if args[i] == "--disk" && i+1 < len(args) {
				args[i+1] = "path=" + filepath.Join(s.cfg.ImageDir, filepath.Base(importDisk)) + ",format=" + format
			}
		}
	}
	for i := range args {
		if args[i] == "--disk" && i+1 < len(args) && strings.HasPrefix(args[i+1], "size=") {
			args[i+1] += ",bus=" + bus
		}
		if args[i] == "--network" && i+1 < len(args) && args[i+1] != "none" && !strings.Contains(args[i+1], "model=") {
			args[i+1] += ",model=" + profile.NIC
		}
	}
	if graphics == "none" {
		for i := 0; i < len(args); i++ {
			if args[i] == "--graphics" && i+2 < len(args) {
				args = append(args[:i], args[i+2:]...)
				break
			}
		}
	} else if graphics == "spice" {
		for i := range args {
			if args[i] == "--graphics" && i+1 < len(args) {
				args[i+1] = "spice,listen=127.0.0.1"
			}
		}
	} else if !knownCreateGraphics(graphics) {
		s.redirectError(w, r, "/hosts/"+host.ID+"/vms/new", "图形控制台无效")
		return
	}
	installed := []string{"--boot", boot}
	if r.Form.Get("vtpm") == "yes" {
		installed = append(installed, "--tpm", "backend.type=emulator,model=tpm-crb,version=2.0")
	}
	args = insertAfterInstallSource(args, installed)
	if r.Form.Get("rng") == "yes" {
		args = append(args, "--rng", "/dev/urandom")
	}
	if action := strings.TrimSpace(r.Form.Get("watchdog")); action != "" {
		args = append(args, "--watchdog", "i6300esb,action="+action)
	}
	args = appendCPU(args, cpu)
	args = append(args, "--video", video)
	for i := range args {
		if args[i] == "--vcpus" && i+1 < len(args) {
			args[i+1] = topology
		}
	}
	if err != nil {
		s.redirectError(w, r, "/hosts/"+host.ID+"/vms/new", err.Error())
		return
	}
	sess, _ := sessionFrom(r.Context())
	if sess.User.Role != "admin" {
		if err := s.db.ReserveVMUsage(r.Context(), sess.User.ID, host.ID, name, vcpuCount, memoryCount, diskCount); err != nil {
			if errors.Is(err, store.ErrQuotaExceeded) {
				s.redirectError(w, r, "/hosts/"+host.ID+"/vms/new", "超出用户资源配额")
				return
			}
			s.logRequestError(r, "reserve VM usage", err)
			s.redirectError(w, r, "/hosts/"+host.ID+"/vms/new", "暂时无法核对该账号的资源配额，请稍后重试")
			return
		}
	}
	jobID, err := s.enqueueCommand(r, sess.User, host.ID, "vm-create", "创建虚拟机 "+name, "virt-install", args, "", boundedOperationTimeout(s.cfg.MaxTimeout, 1800))
	if err != nil {
		if sess.User.Role != "admin" {
			if releaseErr := s.db.ReleaseVMUsage(r.Context(), sess.User.ID, host.ID, name); releaseErr != nil {
				s.logRequestError(r, "release VM usage after enqueue failure", releaseErr)
			}
		}
		s.redirectError(w, r, "/hosts/"+host.ID+"/vms/new", err.Error())
		return
	}
	// #nosec G710 -- jobID is generated by the enqueue path and the destination is a local fixed prefix.
	http.Redirect(w, r, "/jobs/"+jobID, http.StatusSeeOther)
}

func openAPISpecVersion() string {
	data, err := staticFS.ReadFile("static/openapi.yaml")
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "  version: ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "  version: "))
		}
	}
	return ""
}

func (s *Server) apiDocsPage(w http.ResponseWriter, r *http.Request) {
	hosts, err := s.db.ListHosts(r.Context())
	exampleHost := ""
	if err == nil {
		for _, host := range hosts {
			if host.Enabled {
				exampleHost = host.ID
				break
			}
		}
	}
	s.render(w, r, "api_docs", pageData{Title: "OpenAPI", Nav: "api", Data: map[string]any{
		"ReadConfigured":     s.cfg.MetricsToken != "" || s.cfg.APIToken != "" || s.cfg.APIAdminToken != "",
		"OperatorConfigured": s.cfg.APIToken != "" || s.cfg.APIAdminToken != "",
		"AdminConfigured":    s.cfg.APIAdminToken != "",
		"ExampleHostID":      exampleHost,
		"SpecVersion":        openAPISpecVersion(),
		"ExampleBaseURL":     exampleBaseURL(s.cfg.Addr),
	}})
}

func (s *Server) imageLibraryPage(w http.ResponseWriter, r *http.Request) {
	images, err := listLibraryImages(s.cfg.ImageDir, r.URL.Query().Get("q"), r.URL.Query().Get("category"))
	mounted, failed := s.mountedInstallers(r)
	page := pageData{Title: "镜像库", Nav: "images", Data: map[string]any{"Images": images, "Query": r.URL.Query().Get("q"), "Category": r.URL.Query().Get("category"), "Unused": unusedInstallers(images, mounted, failed)}}
	if err != nil {
		page.Flash, page.FlashType = "无法读取镜像目录。", "error"
	}
	s.render(w, r, "images", page)
}

func (s *Server) mountedInstallers(r *http.Request) ([]cdromMedia, int) {
	hosts, err := s.visibleHosts(r)
	if err != nil {
		return nil, 1
	}
	ctx, cancel := context.WithTimeout(r.Context(), hostPageProbeTimeout)
	defer cancel()
	var mounted []cdromMedia
	failed := 0
	for _, host := range hosts {
		domains, err := s.libvirt.ListDomains(ctx, host.ID)
		if err != nil {
			failed++
			continue
		}
		domains, err = s.domainsVisibleToSession(r, host.ID, domains)
		if err != nil {
			failed++
			continue
		}
		for _, domain := range domains {
			output, err := s.libvirt.BlockDevices(ctx, host.ID, domain.Name)
			if err != nil {
				failed++
				continue
			}
			mounted = append(mounted, cdromMediaList(libvirt.ParseBlockDevices(output))...)
		}
	}
	return mounted, failed
}

// libraryReferences lists image file names attached as a disk or optical
// drive on a visible VM. A host or domain that cannot be read counts as
// incomplete so deletion is refused instead of treating silence as unused.
func (s *Server) libraryReferences(r *http.Request) (names []string, incomplete bool) {
	hosts, err := s.visibleHosts(r)
	if err != nil {
		return nil, true
	}
	ctx, cancel := context.WithTimeout(r.Context(), hostPageProbeTimeout)
	defer cancel()
	seen := map[string]bool{}
	for _, host := range hosts {
		domains, err := s.libvirt.ListDomains(ctx, host.ID)
		if err != nil {
			incomplete = true
			continue
		}
		domains, err = s.domainsVisibleToSession(r, host.ID, domains)
		if err != nil {
			incomplete = true
			continue
		}
		for _, domain := range domains {
			output, err := s.libvirt.BlockDevices(ctx, host.ID, domain.Name)
			if err != nil {
				incomplete = true
				continue
			}
			for _, device := range libvirt.ParseBlockDevices(output) {
				source := strings.TrimSpace(device.Source)
				if source == "" || source == "-" {
					continue
				}
				name := filepath.Base(strings.ReplaceAll(source, "\\", "/"))
				if !validLibraryName(name) || seen[name] {
					continue
				}
				seen[name] = true
				names = append(names, name)
			}
		}
	}
	return names, incomplete
}

func (s *Server) imageLibraryUpload(w http.ResponseWriter, r *http.Request) {
	// Memory spills to disk after 32 MiB. The file itself is still capped at
	// libraryUploadLimit while streaming into the image directory.
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		s.logRequestError(r, "parse image upload", err)
		s.redirectError(w, r, "/images", "上传内容无效")
		return
	}
	sess, _ := sessionFrom(r.Context())
	if subtle.ConstantTimeCompare([]byte(r.FormValue("_csrf")), []byte(sess.CSRFToken)) != 1 {
		s.renderError(w, r, http.StatusForbidden, "CSRF 校验失败", "页面已过期，请刷新后重试。")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		s.redirectError(w, r, "/images", "请选择镜像文件")
		return
	}
	defer file.Close()
	// ParseMultipartForm keeps only the base name, so "../x.iso" arrives as
	// "x.iso". Reject the raw Content-Disposition filename before that.
	if !validLibraryName(multipartFileName(r, "file")) {
		s.redirectError(w, r, "/images", "文件名只允许字母、数字、点和短横线")
		return
	}
	if err := saveLibraryUpload(s.cfg.ImageDir, header.Filename, file, libraryUploadLimit); err != nil {
		s.redirectError(w, r, "/images", err.Error())
		return
	}
	http.Redirect(w, r, "/images", http.StatusSeeOther)
}

func multipartFileName(r *http.Request, field string) string {
	if r.MultipartForm == nil {
		return ""
	}
	files := r.MultipartForm.File[field]
	if len(files) == 0 || files[0] == nil {
		return ""
	}
	return contentDispositionFileName(files[0].Header)
}

func contentDispositionFileName(header map[string][]string) string {
	disposition := ""
	for key, values := range header {
		if strings.EqualFold(key, "Content-Disposition") && len(values) > 0 {
			disposition = values[0]
			break
		}
	}
	_, params, err := mime.ParseMediaType(disposition)
	if err != nil {
		return ""
	}
	return params["filename"]
}

func (s *Server) imageLibraryDelete(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.Form.Get("name"))
	referenced, incomplete := s.libraryReferences(r)
	if incomplete {
		s.redirectError(w, r, "/images", "有主机暂时读不到磁盘，已阻止删除")
		return
	}
	if err := deleteLibraryImage(s.cfg.ImageDir, name, referenced); err != nil {
		s.redirectError(w, r, "/images", err.Error())
		return
	}
	sess, _ := sessionFrom(r.Context())
	s.audit.Record(r.Context(), store.Audit{ActorID: sess.User.ID, ActorName: sess.User.Username, Action: "image.deleted", RemoteIP: s.clientIP(r), Detail: map[string]any{"name": name}})
	http.Redirect(w, r, flashURL("/images", "镜像已删除", "ok"), http.StatusSeeOther)
}

func (s *Server) imageLibraryChecksum(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.Form.Get("name"))
	sum, err := libraryChecksum(s.cfg.ImageDir, name)
	if err != nil {
		s.redirectError(w, r, "/images", err.Error())
		return
	}
	// 校验完成后回到镜像库。目标只使用固定路径，镜像名和校验值不进入重定向地址。
	http.Redirect(w, r, flashURL("/images", "SHA256 "+sum, "ok"), http.StatusSeeOther)
}

func (s *Server) imageLibraryFetch(w http.ResponseWriter, r *http.Request) {
	if err := fetchLibraryURL(s.cfg.ImageDir, strings.TrimSpace(r.Form.Get("name")), strings.TrimSpace(r.Form.Get("source")), strings.TrimSpace(r.Form.Get("url")), strings.TrimSpace(r.Form.Get("sha256"))); err != nil {
		s.redirectError(w, r, "/images", err.Error())
		return
	}
	http.Redirect(w, r, "/images", http.StatusSeeOther)
}

func listInstallISOs(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	out := make([]string, 0)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".iso") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		if validInstallISO(dir, path) {
			out = append(out, path)
		}
	}
	return out
}

func validInstallISO(dir, path string) bool {
	if !strings.HasSuffix(strings.ToLower(path), ".iso") || strings.Contains(path, "..") {
		return false
	}
	root := filepath.Clean(dir)
	clean := filepath.Clean(path)
	rel, err := filepath.Rel(root, clean)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
		return false
	}
	info, err := os.Stat(clean) // #nosec G703 -- clean is confined to the configured image directory and a regular .iso name.
	return err == nil && info.Mode().IsRegular()
}

func defaultForm(r *http.Request, key, fallback string) string {
	if value := strings.TrimSpace(r.Form.Get(key)); value != "" {
		return value
	}
	return fallback
}

type balloonView struct {
	Current   string
	GuestUsed string
	Reclaimed string
}

func balloonFromStats(item libvirt.DomainResourceStats) balloonView {
	view := balloonView{Current: formatKiB(item.BalloonCurrent), GuestUsed: "未报告", Reclaimed: "未报告"}
	if used, ok := guestMemoryUsedKiB(item); ok {
		view.GuestUsed = formatKiB(used)
		if item.BalloonCurrent > used {
			view.Reclaimed = formatKiB(item.BalloonCurrent - used)
		} else {
			view.Reclaimed = formatKiB(0)
		}
	}
	return view
}

func spiceOnly(domainXML string) bool {
	displays := libvirt.ParseGraphics(domainXML)
	if len(displays) == 0 {
		return false
	}
	for _, display := range displays {
		if display.Type == "vnc" {
			return false
		}
	}
	for _, display := range displays {
		if display.Type == "spice" {
			return true
		}
	}
	return false
}
