package web

import (
	"net/http"
	"net/url"
	"strings"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/secret"
	"webvirtcloud-go/internal/store"
)

type migrationCheck struct {
	OK      bool
	Reasons []string
}

func (s *Server) migrationPrecheck(r *http.Request, sourceID string, devices []libvirt.BlockDevice) migrationCheck {
	hosts, hostErr := s.db.ListHosts(r.Context())
	healthRows, healthErr := s.db.ListHostHealth(r.Context())
	if hostErr != nil || healthErr != nil {
		return migrationCheck{Reasons: []string{"无法核对目标主机，迁移前检查未通过"}}
	}
	healthByID := make(map[string]store.HostHealth, len(healthRows))
	for _, item := range healthRows {
		healthByID[item.HostID] = item
	}
	source, ok := hostByID(hosts, sourceID)
	sourceReachable := ok && source.Enabled && healthByID[sourceID].Reachable
	targetID := migrationTargetHostID(s.cipher, hosts, healthByID, sourceID, strings.TrimSpace(r.FormValue("target")))
	target, targetOK := hostByID(hosts, targetID)
	targetReachable := targetOK && eligibleMigrationTarget(target, healthByID[targetID])
	sourceActive, sourceJobErr := s.db.HostHasActiveJobs(r.Context(), sourceID)
	targetActive := false
	var targetJobErr error
	if targetOK && target.ID != sourceID {
		targetActive, targetJobErr = s.db.HostHasActiveJobs(r.Context(), target.ID)
	}
	if sourceJobErr != nil || targetJobErr != nil {
		return migrationCheck{Reasons: []string{"无法核对主机任务锁，迁移前检查未通过"}}
	}
	return checkMigration(sourceReachable, targetReachable, sourceActive, targetActive, devices)
}

func (s *Server) migrationPrecheckTarget(r *http.Request, sourceID, target string, devices []libvirt.BlockDevice) migrationCheck {
	clone := r.Clone(r.Context())
	form := url.Values{}
	if r.Form != nil {
		for key, value := range r.Form {
			form[key] = append([]string(nil), value...)
		}
	}
	form.Set("target", strings.TrimSpace(target))
	clone.Form = form
	return s.migrationPrecheck(clone, sourceID, devices)
}

func hostByID(hosts []store.Host, id string) (store.Host, bool) {
	for _, host := range hosts {
		if host.ID == id {
			return host, true
		}
	}
	return store.Host{}, false
}

func eligibleMigrationTarget(host store.Host, health store.HostHealth) bool {
	return host.ID != "" && host.Enabled && !host.Maintenance && health.Reachable && health.HostID == host.ID
}

// migrationTargetHostID matches an operator URI to a registered host. An empty
// URI keeps the previous "any other reachable host" display check. A URI that
// names a known but unusable host returns that host so the reason stays
// specific. A URI that matches nothing returns a sentinel so the check fails
// closed instead of accepting some other reachable host.
func migrationTargetHostID(cipher *secret.Cipher, hosts []store.Host, health map[string]store.HostHealth, sourceID, rawTarget string) string {
	target := strings.TrimSpace(rawTarget)
	if target == "" {
		for _, host := range hosts {
			if host.ID != sourceID && eligibleMigrationTarget(host, health[host.ID]) {
				return host.ID
			}
		}
		return ""
	}
	want, ok := migrationURIIdentity(target)
	if !ok {
		return "invalid-migration-target"
	}
	matched := ""
	for _, host := range hosts {
		if host.ID == sourceID || cipher == nil {
			continue
		}
		plain, err := libvirt.DecryptURI(cipher, host)
		if err != nil {
			continue
		}
		got, ok := migrationURIIdentity(plain)
		if ok && got == want {
			if matched != "" {
				return "invalid-migration-target"
			}
			matched = host.ID
		}
	}
	if matched == "" {
		return "invalid-migration-target"
	}
	return matched
}

func migrationURIIdentity(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.ContainsAny(raw, " \t\r\n") {
		return "", false
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" {
		return "", false
	}
	if parsed.Scheme != "qemu+ssh" && parsed.Scheme != "qemu+tls" {
		return "", false
	}
	if parsed.User != nil {
		if parsed.User.Username() == "" || parsed.User.Username() == "-" {
			return "", false
		}
		if _, hasPassword := parsed.User.Password(); hasPassword {
			return "", false
		}
	}
	if parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", false
	}
	return strings.ToLower(parsed.Scheme + "://" + parsed.Host + parsed.EscapedPath()), true
}

func checkMigration(sourceReachable, targetReachable bool, sourceActive, targetActive bool, devices []libvirt.BlockDevice) migrationCheck {
	var reasons []string
	if !sourceReachable {
		reasons = append(reasons, "源主机最近一次探活不可达")
	}
	if !targetReachable {
		reasons = append(reasons, "没有可达的其他目标主机")
	}
	if sourceActive || targetActive {
		reasons = append(reasons, "源主机或目标主机已有活动写任务，迁移前需要避开锁冲突")
	}
	shared := false
	for _, device := range devices {
		if device.Device == "disk" && sharedDiskSource(device.Source) {
			shared = true
		}
	}
	if !shared {
		reasons = append(reasons, "没有发现共享存储磁盘，本地 qcow2 或 ISO 不能直接在线迁移")
	}
	return migrationCheck{OK: len(reasons) == 0, Reasons: reasons}
}

func sharedDiskSource(source string) bool {
	source = strings.TrimSpace(source)
	if source == "" || source == "-" || strings.ContainsAny(source, " \t\r\n") {
		return false
	}
	lower := strings.ToLower(source)
	if strings.HasPrefix(lower, "rbd:") || strings.HasPrefix(lower, "nbd:") || strings.HasPrefix(lower, "iscsi:") || strings.HasPrefix(lower, "gluster:") {
		return !strings.Contains(source, "..")
	}
	if strings.HasPrefix(source, "/dev/disk/by-id/") || strings.HasPrefix(source, "/dev/mapper/") || strings.HasPrefix(source, "/dev/rbd/") {
		rest := strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(source, "/dev/disk/by-id/"), "/dev/mapper/"), "/dev/rbd/")
		return rest != "" && rest != "." && rest != ".." && !strings.Contains(rest, "..") && !strings.Contains(rest, "//")
	}
	// host:/export/name is the libvirt netfs form. A single slash, a relative
	// export, or a local absolute path is not shared storage.
	host, export, ok := strings.Cut(source, ":")
	if !ok || host == "" || strings.Contains(host, "/") || !strings.HasPrefix(export, "/") || strings.Contains(export, "..") {
		return false
	}
	if strings.HasPrefix(export, "//") {
		return false
	}
	return true
}
