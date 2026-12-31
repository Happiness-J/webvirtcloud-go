package store

import (
	"context"
	"time"
)

type MetricSample struct {
	HostID        string
	VMName        string
	CPUPercent    *float64
	MemoryPercent *float64
	DiskReadBps   int64
	DiskWriteBps  int64
	NetRxBytes    int64
	NetTxBytes    int64
	CPUTimeNs     int64
	SampledAt     time.Time
}

func (db *Store) AddMetricSample(ctx context.Context, sample MetricSample) error {
	_, err := db.pool.Exec(ctx, `INSERT INTO metric_samples(host_id, vm_name, cpu_percent, memory_percent, disk_read_bps, disk_write_bps, net_rx_bytes, net_tx_bytes, cpu_time_ns, sampled_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`, sample.HostID, sample.VMName, sample.CPUPercent, sample.MemoryPercent, sample.DiskReadBps, sample.DiskWriteBps, sample.NetRxBytes, sample.NetTxBytes, sample.CPUTimeNs, sample.SampledAt)
	return err
}

func (db *Store) ListMetricSamples(ctx context.Context, hostID, vmName string, since time.Time) ([]MetricSample, error) {
	rows, err := db.pool.Query(ctx, `SELECT host_id, vm_name, cpu_percent, memory_percent, disk_read_bps, disk_write_bps, net_rx_bytes, net_tx_bytes, cpu_time_ns, sampled_at FROM metric_samples WHERE host_id=$1 AND vm_name=$2 AND sampled_at>=$3 ORDER BY sampled_at`, hostID, vmName, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MetricSample
	for rows.Next() {
		var sample MetricSample
		if err := rows.Scan(&sample.HostID, &sample.VMName, &sample.CPUPercent, &sample.MemoryPercent, &sample.DiskReadBps, &sample.DiskWriteBps, &sample.NetRxBytes, &sample.NetTxBytes, &sample.CPUTimeNs, &sample.SampledAt); err != nil {
			return nil, err
		}
		out = append(out, sample)
	}
	return out, rows.Err()
}

func (db *Store) LatestMetricSample(ctx context.Context, hostID, vmName string) (*MetricSample, error) {
	rows, err := db.ListMetricSamples(ctx, hostID, vmName, time.Now().Add(-2*time.Hour))
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}
	latest := rows[len(rows)-1]
	return &latest, nil
}

// ListHostMetricSamples returns every virtual machine sample on one host since
// the cutoff, oldest first, capped at limit rows. Callers that need a bounded
// chart downsample the result; this query does not invent buckets.
// ListRecentMetricSamples returns samples for the given hosts since the cutoff,
// oldest first. One query covers every host and virtual machine so a list page
// does not issue one lookup per row. The limit is a hard cap; callers that
// need a chart downsample afterwards. A nil or empty host list returns no rows.
func (db *Store) ListRecentMetricSamples(ctx context.Context, hostIDs []string, since time.Time, limit int) ([]MetricSample, error) {
	if len(hostIDs) == 0 {
		return nil, nil
	}
	if limit < 1 {
		limit = 1
	}
	rows, err := db.pool.Query(ctx, `SELECT host_id, vm_name, cpu_percent, memory_percent, disk_read_bps, disk_write_bps, net_rx_bytes, net_tx_bytes, cpu_time_ns, sampled_at FROM metric_samples WHERE host_id = ANY($1) AND sampled_at>=$2 ORDER BY sampled_at, host_id, vm_name LIMIT $3`, hostIDs, since, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MetricSample
	for rows.Next() {
		var sample MetricSample
		if err := rows.Scan(&sample.HostID, &sample.VMName, &sample.CPUPercent, &sample.MemoryPercent, &sample.DiskReadBps, &sample.DiskWriteBps, &sample.NetRxBytes, &sample.NetTxBytes, &sample.CPUTimeNs, &sample.SampledAt); err != nil {
			return nil, err
		}
		out = append(out, sample)
	}
	return out, rows.Err()
}

func (db *Store) ListHostMetricSamples(ctx context.Context, hostID string, since time.Time, limit int) ([]MetricSample, error) {
	if limit < 1 {
		limit = 1
	}
	rows, err := db.pool.Query(ctx, `SELECT host_id, vm_name, cpu_percent, memory_percent, disk_read_bps, disk_write_bps, net_rx_bytes, net_tx_bytes, cpu_time_ns, sampled_at FROM metric_samples WHERE host_id=$1 AND sampled_at>=$2 ORDER BY sampled_at, vm_name LIMIT $3`, hostID, since, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MetricSample
	for rows.Next() {
		var sample MetricSample
		if err := rows.Scan(&sample.HostID, &sample.VMName, &sample.CPUPercent, &sample.MemoryPercent, &sample.DiskReadBps, &sample.DiskWriteBps, &sample.NetRxBytes, &sample.NetTxBytes, &sample.CPUTimeNs, &sample.SampledAt); err != nil {
			return nil, err
		}
		out = append(out, sample)
	}
	return out, rows.Err()
}
