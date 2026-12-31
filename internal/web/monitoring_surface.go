package web

import (
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

const (
	monitoringSampleCap = 8000
	monitoringBucketCap = 60
)

func (s *Server) monitoringData(w http.ResponseWriter, r *http.Request) {
	host, err := s.db.GetHost(r.Context(), r.PathValue("id"))
	if err != nil {
		writeAPIError(w, r, http.StatusNotFound, "host_not_found", "Host not found")
		return
	}
	if err := s.ensureHostVisible(r, host.ID); err != nil {
		if s.writeHiddenHostAPI(w, r, err, "monitoring data") {
			return
		}
	}
	window, label, ok := metricWindow(r.URL.Query().Get("range"))
	if !ok {
		writeAPIError(w, r, http.StatusBadRequest, "invalid_range", "History range must be 5m, 15m, 1h, 6h, or 24h")
		return
	}
	now := time.Now()
	samples, err := s.db.ListHostMetricSamples(r.Context(), host.ID, now.Add(-window), monitoringSampleCap)
	if err != nil {
		writeAPIError(w, r, http.StatusInternalServerError, "metrics_unavailable", "Could not read metric history")
		return
	}
	rules, err := s.db.ListAlertRules(r.Context(), host.ID)
	if err != nil {
		writeAPIError(w, r, http.StatusInternalServerError, "metrics_unavailable", "Could not read alert rules")
		return
	}
	var hostCPU *float64
	if hostCPUPercentValue, ok := hostCPUPercent(s.libvirt.HostResourceStats(r.Context(), host.ID)); ok {
		hostCPU = &hostCPUPercentValue
	}
	domains, domainsErr := s.libvirt.ListDomains(r.Context(), host.ID)
	payload := buildMonitoringPayload(label, window, now, samples, rules, domains, domainsErr == nil, hostCPU)
	writeJSON(w, http.StatusOK, payload)
}

type monitoringPayload struct {
	Range          string            `json:"range"`
	BucketSeconds  int               `json:"bucket_seconds"`
	Downsample     string            `json:"downsample"`
	Sampled        bool              `json:"sampled"`
	KPI            monitoringKPI     `json:"kpi"`
	Series         []monitoringPoint `json:"series"`
	VMs            []monitoringVM    `json:"vms"`
	Alerts         []monitoringAlert `json:"alerts"`
	InventoryKnown bool              `json:"inventory_known"`
}

type monitoringKPI struct {
	CPUPercent    *float64 `json:"cpu_percent"`
	CPUSource     string   `json:"cpu_source,omitempty"`
	MemoryPercent *float64 `json:"memory_percent"`
	RunningVMs    *int     `json:"running_vms"`
	VMTotal       *int     `json:"vm_total"`
	NetBps        *int64   `json:"net_bps"`
	DiskBps       *int64   `json:"disk_bps"`
	SampledAt     string   `json:"sampled_at,omitempty"`
	SparkCPU      string   `json:"spark_cpu"`
	SparkMemory   string   `json:"spark_memory"`
	SparkRunning  string   `json:"spark_running"`
	SparkNet      string   `json:"spark_net"`
	SparkDisk     string   `json:"spark_disk"`
}

type monitoringPoint struct {
	At            time.Time `json:"at"`
	CPUPercent    *float64  `json:"cpu_percent"`
	MemoryPercent *float64  `json:"memory_percent"`
	RunningVMs    int       `json:"running_vms"`
	NetRxBps      *int64    `json:"net_rx_bps"`
	NetTxBps      *int64    `json:"net_tx_bps"`
	NetBps        *int64    `json:"net_bps"`
	DiskReadBps   *int64    `json:"disk_read_bps"`
	DiskWriteBps  *int64    `json:"disk_write_bps"`
	DiskBps       *int64    `json:"disk_bps"`
}

type monitoringVM struct {
	Name          string   `json:"name"`
	State         string   `json:"state"`
	CPUPercent    *float64 `json:"cpu_percent"`
	MemoryPercent *float64 `json:"memory_percent"`
	DiskReadBps   *int64   `json:"disk_read_bps"`
	DiskWriteBps  *int64   `json:"disk_write_bps"`
	NetRxBps      *int64   `json:"net_rx_bps"`
	NetTxBps      *int64   `json:"net_tx_bps"`
	SampledAt     string   `json:"sampled_at,omitempty"`
	SparkCPU      string   `json:"spark_cpu"`
	SparkMemory   string   `json:"spark_memory"`
}

type monitoringAlert struct {
	VM        string  `json:"vm"`
	Metric    string  `json:"metric"`
	Value     float64 `json:"value"`
	Threshold float64 `json:"threshold"`
}

type monitorRate struct {
	at        time.Time
	cpu       *float64
	memory    *float64
	diskRead  *int64
	diskWrite *int64
	netRx     *int64
	netTx     *int64
}

func buildMonitoringPayload(label string, window time.Duration, now time.Time, samples []store.MetricSample, rules []store.AlertRule, domains []libvirt.Domain, inventoryKnown bool, hostCPU *float64) monitoringPayload {
	byVM := map[string][]store.MetricSample{}
	names := map[string]string{}
	for _, sample := range samples {
		byVM[sample.VMName] = append(byVM[sample.VMName], sample)
		names[sample.VMName] = sample.VMName
	}
	state := map[string]string{}
	if inventoryKnown {
		for _, domain := range domains {
			names[domain.Name] = domain.Name
			state[domain.Name] = domain.State
		}
	}
	rates := map[string][]monitorRate{}
	for name, rows := range byVM {
		rates[name] = monitorRates(rows)
	}
	bucket := monitoringBucket(window)
	points := aggregateMonitoring(rates, now.Add(-window), now, bucket)
	kpi := monitoringKPIFrom(points)
	if inventoryKnown {
		running, total := 0, len(domains)
		for _, domain := range domains {
			if domain.State == "running" {
				running++
			}
		}
		kpi.RunningVMs = &running
		kpi.VMTotal = &total
	}
	if kpi.CPUPercent != nil {
		kpi.CPUSource = "guests"
	}
	if kpi.RunningVMs == nil {
		if running, total, ok := sampledVMCounts(rates); ok {
			kpi.RunningVMs = &running
			kpi.VMTotal = &total
		}
	}
	vms := make([]monitoringVM, 0, len(names))
	for name := range names {
		row := monitoringVM{Name: name, State: state[name]}
		if series := rates[name]; len(series) > 0 {
			last := series[len(series)-1]
			row.CPUPercent = last.cpu
			row.MemoryPercent = last.memory
			row.DiskReadBps = last.diskRead
			row.DiskWriteBps = last.diskWrite
			row.NetRxBps = last.netRx
			row.NetTxBps = last.netTx
			row.SampledAt = last.at.UTC().Format(time.RFC3339)
			row.SparkCPU = sparkline(seriesCPU(series), 100)
			row.SparkMemory = sparkline(seriesMemory(series), 100)
		}
		vms = append(vms, row)
	}
	sort.Slice(vms, func(i, j int) bool { return vms[i].Name < vms[j].Name })
	payload := monitoringPayload{
		Range: label, BucketSeconds: int(bucket.Seconds()),
		Downsample: "mean of measured rates inside equal time buckets, at most 60 buckets; raw rows capped at 8000 oldest-first",
		Sampled:    len(samples) > 0, KPI: kpi, Series: points, VMs: vms,
		Alerts: monitoringAlerts(rules, rates, hostCPU, kpi.CPUPercent), InventoryKnown: inventoryKnown,
	}
	return payload
}

func monitorRates(samples []store.MetricSample) []monitorRate {
	points := metricChartPoints(samples)
	out := make([]monitorRate, len(points))
	for i, point := range points {
		out[i] = monitorRate{
			at: point.SampledAt, cpu: point.CPUPercent, memory: point.MemoryPercent,
			diskRead: point.DiskReadBps, diskWrite: point.DiskWriteBps,
			netRx: point.NetRxBps, netTx: point.NetTxBps,
		}
	}
	return out
}

func monitoringBucket(window time.Duration) time.Duration {
	bucket := window / monitoringBucketCap
	if bucket < time.Minute {
		bucket = time.Minute
	}
	return bucket
}

func aggregateMonitoring(rates map[string][]monitorRate, start, end time.Time, bucket time.Duration) []monitoringPoint {
	if bucket <= 0 || !end.After(start) {
		return nil
	}
	type acc struct {
		cpu, mem                          []float64
		netRx, netTx, diskRead, diskWrite []int64
		seen                              map[string]struct{}
	}
	var buckets []acc
	indexOf := func(at time.Time) int {
		if at.Before(start) || !at.Before(end.Add(time.Second)) {
			return -1
		}
		n := int(at.Sub(start) / bucket)
		for len(buckets) <= n {
			buckets = append(buckets, acc{seen: map[string]struct{}{}})
		}
		return n
	}
	for name, series := range rates {
		for _, point := range series {
			n := indexOf(point.at)
			if n < 0 {
				continue
			}
			if point.cpu != nil {
				buckets[n].cpu = append(buckets[n].cpu, *point.cpu)
			}
			if point.memory != nil {
				buckets[n].mem = append(buckets[n].mem, *point.memory)
			}
			if point.netRx != nil {
				buckets[n].netRx = append(buckets[n].netRx, *point.netRx)
			}
			if point.netTx != nil {
				buckets[n].netTx = append(buckets[n].netTx, *point.netTx)
			}
			if point.diskRead != nil {
				buckets[n].diskRead = append(buckets[n].diskRead, *point.diskRead)
			}
			if point.diskWrite != nil {
				buckets[n].diskWrite = append(buckets[n].diskWrite, *point.diskWrite)
			}
			buckets[n].seen[name] = struct{}{}
		}
	}
	out := make([]monitoringPoint, 0, len(buckets))
	for i, item := range buckets {
		point := monitoringPoint{At: start.Add(time.Duration(i) * bucket), RunningVMs: len(item.seen)}
		point.CPUPercent = meanFloat(item.cpu)
		point.MemoryPercent = meanFloat(item.mem)
		point.NetRxBps = meanInt(item.netRx)
		point.NetTxBps = meanInt(item.netTx)
		point.NetBps = sumOptional(point.NetRxBps, point.NetTxBps)
		point.DiskReadBps = meanInt(item.diskRead)
		point.DiskWriteBps = meanInt(item.diskWrite)
		point.DiskBps = sumOptional(point.DiskReadBps, point.DiskWriteBps)
		out = append(out, point)
	}
	return out
}

func meanFloat(values []float64) *float64 {
	if len(values) == 0 {
		return nil
	}
	var sum float64
	for _, value := range values {
		sum += value
	}
	avg := sum / float64(len(values))
	return &avg
}

func sumOptional(left, right *int64) *int64 {
	if left == nil && right == nil {
		return nil
	}
	var sum int64
	if left != nil {
		sum += *left
	}
	if right != nil {
		sum += *right
	}
	return &sum
}

func meanInt(values []int64) *int64 {
	if len(values) == 0 {
		return nil
	}
	var sum int64
	for _, value := range values {
		sum += value
	}
	avg := sum / int64(len(values))
	return &avg
}

func monitoringKPIFrom(points []monitoringPoint) monitoringKPI {
	kpi := monitoringKPI{
		SparkCPU:     sparkline(pointFloat(points, func(p monitoringPoint) *float64 { return p.CPUPercent }), 100),
		SparkMemory:  sparkline(pointFloat(points, func(p monitoringPoint) *float64 { return p.MemoryPercent }), 100),
		SparkRunning: sparkline(pointCount(points), 0),
		SparkNet:     sparkline(pointInt(points, func(p monitoringPoint) *int64 { return p.NetBps }), 0),
		SparkDisk:    sparkline(pointInt(points, func(p monitoringPoint) *int64 { return p.DiskBps }), 0),
	}
	for i := len(points) - 1; i >= 0; i-- {
		point := points[i]
		if kpi.CPUPercent == nil && point.CPUPercent != nil {
			kpi.CPUPercent = point.CPUPercent
		}
		if kpi.MemoryPercent == nil && point.MemoryPercent != nil {
			kpi.MemoryPercent = point.MemoryPercent
		}
		if kpi.NetBps == nil && point.NetBps != nil {
			kpi.NetBps = point.NetBps
		}
		if kpi.DiskBps == nil && point.DiskBps != nil {
			kpi.DiskBps = point.DiskBps
		}
		if kpi.SampledAt == "" && (point.CPUPercent != nil || point.MemoryPercent != nil || point.NetBps != nil || point.DiskBps != nil || point.RunningVMs > 0) {
			kpi.SampledAt = point.At.UTC().Format(time.RFC3339)
		}
	}
	return kpi
}

func sampledVMCounts(rates map[string][]monitorRate) (running, total int, ok bool) {
	if len(rates) == 0 {
		return 0, 0, false
	}
	var newest time.Time
	for _, series := range rates {
		if len(series) == 0 {
			continue
		}
		if series[len(series)-1].at.After(newest) {
			newest = series[len(series)-1].at
		}
	}
	if newest.IsZero() {
		return 0, 0, false
	}
	for _, series := range rates {
		if len(series) == 0 {
			continue
		}
		last := series[len(series)-1]
		if last.at.Before(newest.Add(-2 * time.Minute)) {
			continue
		}
		total++
		if last.cpu != nil || last.memory != nil {
			running++
		}
	}
	return running, total, total > 0
}

func monitoringAlerts(rules []store.AlertRule, rates map[string][]monitorRate, hostCPU, sampledCPU *float64) []monitoringAlert {
	var out []monitoringAlert
	for _, rule := range rules {
		if !rule.Enabled {
			continue
		}
		switch rule.Metric {
		case "memory":
			if rule.VMName == "" {
				continue
			}
			value, ok := latestMemory(rates[rule.VMName])
			if ok && value >= rule.Threshold {
				out = append(out, monitoringAlert{VM: rule.VMName, Metric: "memory", Value: value, Threshold: rule.Threshold})
			}
		case "cpu":
			if rule.VMName != "" {
				continue
			}
			value, ok := hostCPUReading(hostCPU, sampledCPU)
			if ok && value >= rule.Threshold {
				out = append(out, monitoringAlert{VM: "", Metric: "cpu", Value: value, Threshold: rule.Threshold})
			}
		}
	}
	return out
}

func hostCPUReading(live, sampled *float64) (float64, bool) {
	if live != nil {
		return *live, true
	}
	if sampled == nil {
		return 0, false
	}
	return *sampled, true
}

func latestMemory(series []monitorRate) (float64, bool) {
	for i := len(series) - 1; i >= 0; i-- {
		if series[i].memory != nil {
			return *series[i].memory, true
		}
	}
	return 0, false
}

func seriesCPU(series []monitorRate) []*float64 {
	out := make([]*float64, len(series))
	for i, point := range series {
		out[i] = point.cpu
	}
	return out
}

func seriesMemory(series []monitorRate) []*float64 {
	out := make([]*float64, len(series))
	for i, point := range series {
		out[i] = point.memory
	}
	return out
}

func pointFloat(points []monitoringPoint, pick func(monitoringPoint) *float64) []*float64 {
	out := make([]*float64, len(points))
	for i, point := range points {
		out[i] = pick(point)
	}
	return out
}

func pointInt(points []monitoringPoint, pick func(monitoringPoint) *int64) []*float64 {
	out := make([]*float64, len(points))
	for i, point := range points {
		if value := pick(point); value != nil {
			number := float64(*value)
			out[i] = &number
		}
	}
	return out
}

func pointCount(points []monitoringPoint) []*float64 {
	out := make([]*float64, len(points))
	for i, point := range points {
		number := float64(point.RunningVMs)
		out[i] = &number
	}
	return out
}

func sparkline(values []*float64, scaleMax float64) string {
	var present []float64
	for _, value := range values {
		if value != nil {
			present = append(present, *value)
		}
	}
	if len(present) == 0 {
		return ""
	}
	max := scaleMax
	if max <= 0 {
		for _, value := range present {
			if value > max {
				max = value
			}
		}
	}
	if max <= 0 {
		max = 1
	}
	parts := make([]string, 0, len(values))
	drawn := 0
	for i, value := range values {
		if value == nil {
			continue
		}
		x := 4
		if len(values) > 1 {
			x = 4 + i*112/(len(values)-1)
		}
		y := 22 - int(*value/max*16)
		if y < 4 {
			y = 4
		}
		if y > 22 {
			y = 22
		}
		parts = append(parts, strconv.Itoa(x)+","+strconv.Itoa(y))
		drawn++
	}
	if drawn == 0 {
		return ""
	}
	return strings.Join(parts, " ")
}

func formatMonitorPercent(value *float64) string {
	if value == nil {
		return "等待采样"
	}
	return strconv.FormatFloat(*value, 'f', 1, 64) + "%"
}

func formatMonitorBps(value *int64) string {
	if value == nil {
		return "等待采样"
	}
	n := *value
	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}
	switch {
	case n >= 1<<30:
		return sign + strconv.FormatFloat(float64(n)/(1<<30), 'f', 1, 64) + " GiB/s"
	case n >= 1<<20:
		return sign + strconv.FormatFloat(float64(n)/(1<<20), 'f', 1, 64) + " MiB/s"
	case n >= 1<<10:
		return sign + strconv.FormatFloat(float64(n)/(1<<10), 'f', 1, 64) + " KiB/s"
	default:
		return sign + strconv.FormatInt(n, 10) + " B/s"
	}
}

func formatMonitorCount(value *int) string {
	if value == nil {
		return "等待采样"
	}
	return strconv.Itoa(*value)
}
