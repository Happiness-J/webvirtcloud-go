package jobs

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"webvirtcloud-go/internal/cluster"
	"webvirtcloud-go/internal/command"
	"webvirtcloud-go/internal/id"
	"webvirtcloud-go/internal/store"
	"webvirtcloud-go/internal/webhook"
)

func (w *Worker) reconcileCluster(ctx context.Context) {
	policy, err := w.store.ClusterPolicy(ctx)
	if err != nil {
		return
	}
	hosts, err := w.store.ListHosts(ctx)
	if err != nil {
		w.log.Warn("list cluster hosts", "error", err)
		return
	}
	previous := map[string]store.HostHealth{}
	if rows, err := w.store.ListHostHealth(ctx); err == nil {
		for _, row := range rows {
			previous[row.HostID] = row
		}
	}
	views := make([]cluster.Host, 0, len(hosts))
	byID := map[string]store.Host{}
	for _, host := range hosts {
		byID[host.ID] = host
		if ctx.Err() != nil {
			return
		}
		view, statsKnown := w.probeHost(ctx, host, previous[host.ID])
		views = append(views, view)
		// History is append-only and read-only. Recording it never places or migrates a VM.
		// A reachable host with a missing CPU or memory sample is not written as 0%.
		if view.Reachable && statsKnown {
			if err := w.store.RecordHostCapacity(ctx, store.HostCapacitySample{
				HostID: host.ID, CPUPercent: view.CPUPercent, MemPercent: view.MemPercent, RunningVMs: view.RunningVMs,
			}); err != nil {
				w.log.Warn("record host capacity", "host_id", host.ID, "error", err)
			}
		}
	}
	if _, err := w.store.PruneHostCapacity(ctx, time.Now().Add(-store.HostCapacityRetention)); err != nil && ctx.Err() == nil {
		w.log.Warn("prune host capacity", "error", err)
	}
	if !policy.Enabled {
		return
	}
	if err := w.store.EnsureSystemUser(ctx, store.User{ID: "system:cluster", Username: "system:cluster", PasswordHash: "disabled", Role: "operator"}); err != nil {
		w.log.Warn("ensure cluster user", "error", err)
		return
	}
	protected, err := w.store.ListProtectedVMs(ctx)
	if err != nil {
		return
	}
	for _, item := range protected {
		source := byID[item.HostID]
		health := previous[item.HostID]
		current := findView(views, item.HostID)
		if source.ID == "" || current.Reachable || health.Failures+1 < policy.FailAfter {
			continue
		}
		decision, err := cluster.Place(views, cluster.Request{VMName: item.VMName, SourceHostID: item.HostID, Policy: policy.Policy, RequireShared: true})
		if err != nil {
			w.log.Warn("place protected vm", "vm", item.VMName, "error", err)
			continue
		}
		if err := command.ValidateMigrationURIPublic(decision.URI); err != nil {
			continue
		}
		// The failed host cannot initiate a live migration. virsh define does
		// not start a domain, so create it from the shared XML in one command.
		xmlPath := "/var/lib/libvirt/images/ha/" + item.VMName + ".xml"
		raw, _ := json.Marshal([]string{"create", xmlPath, "--validate"})
		job := store.Job{ID: id.New("job"), UserID: "system:cluster", HostID: decision.HostID, Kind: "vm-action", Label: "故障重启 " + item.VMName, Tool: "virsh", ArgsJSON: string(raw), TimeoutSeconds: 300, DedupeKey: "ha:" + item.HostID + ":" + item.VMName}
		if err := w.store.EnqueueJob(ctx, job); err != nil && !store.IsDuplicateJob(err) {
			w.log.Warn("enqueue failover", "vm", item.VMName, "error", err)
		}
	}
}

func (w *Worker) probeHost(ctx context.Context, host store.Host, previous store.HostHealth) (cluster.Host, bool) {
	view := cluster.Host{ID: host.ID, Name: host.Name, Enabled: host.Enabled, Maintenance: host.Maintenance}
	if !host.Enabled {
		// A disabled host is an operator choice, not an outage. Probing it would
		// still show a live load and could mark the host unreachable.
		return view, false
	}
	uri, err := w.cipher.OpenFor("host:"+host.ID, host.URICiphertext)
	if err != nil {
		return view, false
	}
	view.URI = strings.TrimSpace(uri)
	probeCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	target, err := command.ResolveTarget(view.URI)
	reachable := false
	statsKnown := false
	if err == nil {
		result, runErr := w.runner.Run(probeCtx, target.Request("virsh", []string{"list", "--name"}, "", true, 4*time.Second))
		reachable = runErr == nil
		if reachable {
			view.RunningVMs = countRunning(result.Stdout)
			cpu, cpuErr := w.runner.Run(probeCtx, target.Request("virsh", []string{"nodecpustats", "--percent"}, "", true, 4*time.Second))
			mem, memErr := w.runner.Run(probeCtx, target.Request("virsh", []string{"nodememstats"}, "", true, 4*time.Second))
			// A failed stats command is the same gap as omitted idle or total.
			// Its stdout is not a sample, so it must not be parsed as 0%.
			view.CPUPercent, view.MemPercent, statsKnown = hostLoadSample(cpu.Stdout, mem.Stdout, previous, cpuErr == nil && memErr == nil)
		}
	}
	view.Reachable = reachable
	view.Recovered = reachable && previous.Failures > 0
	health := store.HostHealth{HostID: host.ID, Reachable: reachable, RunningVMs: view.RunningVMs, CPUPercent: view.CPUPercent, MemPercent: view.MemPercent, Recovered: view.Recovered}
	if reachable {
		health.Failures = 0
	} else {
		health.Failures = nextHostHealthFailures(previous.Failures)
		if previous.Failures == 0 && w.hooks != nil {
			w.hooks.Send(webhook.Event{Action: "host.unreachable", HostID: host.ID, Detail: map[string]any{"failures": health.Failures}})
		}
	}
	if err := w.store.RecordHostHealth(ctx, health); err != nil {
		w.log.Warn("record host health", "host_id", host.ID, "error", err)
	}
	return view, statsKnown
}

func nextHostHealthFailures(previous int) int {
	if previous < 0 {
		return 1
	}
	if previous >= store.MaxHostHealthFailures {
		return store.MaxHostHealthFailures
	}
	return previous + 1
}

func findView(views []cluster.Host, id string) cluster.Host {
	for _, view := range views {
		if view.ID == id {
			return view
		}
	}
	return cluster.Host{}
}

func countRunning(value string) int {
	count := 0
	for _, line := range strings.Split(value, "\n") {
		if strings.TrimSpace(line) != "" {
			count++
		}
	}
	return count
}

// cpuUsedPercent matches the operations page: instantaneous use is the
// complement of idle. nodecpustats "usage" also folds in iowait and guest
// time, so the two readings disagree on the same sample.
func cpuUsedPercent(output string) float64 {
	used, ok := cpuUsedPercentPresent(output)
	if !ok {
		return 0
	}
	return used
}

// cpuUsedPercentPresent reports whether idle was a percentage. A missing or
// unparsable idle line is not zero use: nodecpustats can omit it while the
// host is still answering virsh list.
func cpuUsedPercentPresent(output string) (float64, bool) {
	raw := strings.TrimSpace(field(output, "idle"))
	if raw == "" {
		return 0, false
	}
	idle, ok := percentPresent(raw)
	if !ok {
		return 0, false
	}
	used := 100 - idle
	if used < 0 {
		used = 0
	}
	if used > 100 {
		used = 100
	}
	return used, true
}

// memoryUsedPercent matches the operations page. Free alone treats cache as
// used; buffers and cache are still available to the host.
func memoryUsedPercent(output string) float64 {
	used, ok := memoryUsedPercentPresent(output)
	if !ok {
		return 0
	}
	return used
}

// memoryUsedPercentPresent reports whether total and free were usable.
// Free above the total, or a sample with no total, is not zero use.
func memoryUsedPercentPresent(output string) (float64, bool) {
	totalRaw := strings.TrimSpace(field(output, "total"))
	freeRaw := strings.TrimSpace(field(output, "free"))
	if totalRaw == "" || freeRaw == "" {
		return 0, false
	}
	total := numberField(output, "total")
	free := numberField(output, "free")
	if total <= 0 || free < 0 || free > total {
		return 0, false
	}
	available := free
	for _, name := range []string{"buffers", "cached"} {
		if strings.TrimSpace(field(output, name)) == "" {
			continue
		}
		value, ok := numberFieldPresent(output, name)
		if !ok {
			return 0, false
		}
		available += value
	}
	// Cache above the total is not a usable sample. Clamping it would store
	// 0% and send placement toward a host whose memory could not be read.
	if available > total {
		return 0, false
	}
	return (total - available) / total * 100, true
}

func field(output, name string) string {
	for _, line := range strings.Split(output, "\n") {
		// zh_CN virsh prints a fullwidth colon, so "闲置： 80.3%" has no
		// ASCII separator. Treating that colon as the same delimiter keeps
		// the sample instead of dropping the line.
		line = strings.ReplaceAll(line, "：", ":")
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key = canonicalHostStat(strings.TrimSpace(key))
		if strings.EqualFold(key, name) {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

// canonicalHostStat maps a localized nodecpustats label onto the English
// field the host probe already reads. zh_CN prints 闲置 instead of idle, so
// a lookup of idle otherwise misses the sample and the last CPU percent is
// kept. English keys pass through. Unknown keys stay so a newer field is
// not dropped.
func canonicalHostStat(key string) string {
	switch key {
	case "闲置":
		return "idle"
	case "用户":
		return "user"
	case "系统":
		return "system"
	case "客户机":
		return "guest"
	case "用法":
		return "usage"
	default:
		return key
	}
}

func numberField(output, name string) float64 {
	number, ok := numberFieldPresent(output, name)
	if !ok {
		return 0
	}
	return number
}

func numberFieldPresent(output, name string) (float64, bool) {
	fields := strings.Fields(field(output, name))
	if len(fields) == 0 {
		return 0, false
	}
	number, err := strconv.ParseFloat(fields[0], 64)
	if err != nil || number < 0 {
		return 0, false
	}
	return number, true
}

func percentPresent(value string) (float64, bool) {
	number, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(value), "%"), 64)
	if err != nil || number < 0 || number > 100 {
		return 0, false
	}
	return number, true
}

// hostLoadSample reads CPU and memory the same way as the operations page.
// Either sample missing, or a failed nodecpustats or nodememstats command,
// keeps the previous percentages and reports the observation as unknown,
// including when there is no previous sample. Command output from a failed
// stats command is not a sample.
func hostLoadSample(cpu, mem string, previous store.HostHealth, commandsOK bool) (float64, float64, bool) {
	if !commandsOK {
		return previous.CPUPercent, previous.MemPercent, false
	}
	cpuUsed, cpuKnown := cpuUsedPercentPresent(cpu)
	memUsed, memKnown := memoryUsedPercentPresent(mem)
	if !cpuKnown || !memKnown {
		return previous.CPUPercent, previous.MemPercent, false
	}
	return cpuUsed, memUsed, true
}
