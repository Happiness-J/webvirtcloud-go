package store

import (
	"context"
	"fmt"

	"webvirtcloud-go/internal/id"
)

type AlertRule struct {
	ID        string
	HostID    string
	VMName    string
	Metric    string
	Threshold float64
	Enabled   bool
	Firing    bool
}

func (db *Store) SaveAlertRule(ctx context.Context, rule AlertRule) error {
	if rule.Metric != "cpu" && rule.Metric != "memory" || rule.Threshold < 1 || rule.Threshold > 100 {
		return fmt.Errorf("告警规则无效")
	}
	if rule.ID == "" {
		rule.ID = id.New("alert")
	}
	_, err := db.pool.Exec(ctx, `INSERT INTO alert_rules(id, host_id, vm_name, metric, threshold, enabled) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT (host_id, vm_name, metric) DO UPDATE SET threshold=EXCLUDED.threshold, enabled=EXCLUDED.enabled`, rule.ID, rule.HostID, rule.VMName, rule.Metric, rule.Threshold, rule.Enabled)
	return err
}

// SetAlertFiring records whether this rule is currently past its threshold.
// A restart reads the stored edge so a still-breached rule is not sent again.
func (db *Store) SetAlertFiring(ctx context.Context, hostID, vmName, metric string, firing bool) error {
	tag, err := db.pool.Exec(ctx, `UPDATE alert_rules SET firing=$4 WHERE host_id=$1 AND vm_name=$2 AND metric=$3 AND enabled`, hostID, vmName, metric, firing)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("告警规则不存在")
	}
	return nil
}

func (db *Store) ListAlertRules(ctx context.Context, hostID string) ([]AlertRule, error) {
	rows, err := db.pool.Query(ctx, `SELECT id, host_id, vm_name, metric, threshold, enabled, firing FROM alert_rules WHERE host_id=$1 AND enabled ORDER BY vm_name, metric`, hostID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AlertRule
	for rows.Next() {
		var rule AlertRule
		if err := rows.Scan(&rule.ID, &rule.HostID, &rule.VMName, &rule.Metric, &rule.Threshold, &rule.Enabled, &rule.Firing); err != nil {
			return nil, err
		}
		out = append(out, rule)
	}
	return out, rows.Err()
}
