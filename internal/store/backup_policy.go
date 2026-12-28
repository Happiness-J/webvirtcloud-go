package store

import (
	"context"
	"fmt"
	"strings"
	"time"

	"webvirtcloud-go/internal/id"
)

type BackupPolicy struct {
	ID            string
	HostID        string
	VMName        string
	IntervalHours int
	RetainCount   int
	Enabled       bool
	NextRunAt     time.Time
	TargetKind    string
	TargetRef     string
}

func (db *Store) SaveBackupPolicy(ctx context.Context, policy BackupPolicy) error {
	if policy.ID == "" {
		policy.ID = id.New("backup")
	}
	if policy.IntervalHours < 1 || policy.IntervalHours > 168 || policy.RetainCount < 1 || policy.RetainCount > 100 {
		return fmt.Errorf("备份策略参数超出范围")
	}
	kind := defaultKind(policy.TargetKind)
	if err := ValidBackupTarget(kind, policy.TargetRef); err != nil {
		return err
	}
	policy.TargetKind = kind
	_, err := db.pool.Exec(ctx, `
		INSERT INTO backup_policies(id, host_id, vm_name, interval_hours, retain_count, enabled, next_run_at, target_kind, target_ref)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)
		ON CONFLICT (host_id, vm_name) DO UPDATE SET interval_hours=EXCLUDED.interval_hours, retain_count=EXCLUDED.retain_count, enabled=EXCLUDED.enabled, next_run_at=EXCLUDED.next_run_at, target_kind=EXCLUDED.target_kind, target_ref=EXCLUDED.target_ref`,
		policy.ID, policy.HostID, policy.VMName, policy.IntervalHours, policy.RetainCount, policy.Enabled, policy.NextRunAt, policy.TargetKind, policy.TargetRef)
	return err
}

func (db *Store) ListDueBackupPolicies(ctx context.Context, now time.Time) ([]BackupPolicy, error) {
	rows, err := db.pool.Query(ctx, `SELECT id, host_id, vm_name, interval_hours, retain_count, enabled, next_run_at, target_kind, target_ref FROM backup_policies WHERE enabled AND next_run_at<=$1 ORDER BY next_run_at`, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BackupPolicy
	for rows.Next() {
		var policy BackupPolicy
		if err := rows.Scan(&policy.ID, &policy.HostID, &policy.VMName, &policy.IntervalHours, &policy.RetainCount, &policy.Enabled, &policy.NextRunAt, &policy.TargetKind, &policy.TargetRef); err != nil {
			return nil, err
		}
		out = append(out, policy)
	}
	return out, rows.Err()
}

func (db *Store) MarkBackupPolicyRun(ctx context.Context, id string, next time.Time) error {
	if strings.TrimSpace(id) == "" || next.IsZero() {
		return fmt.Errorf("备份策略无法推进")
	}
	tag, err := db.pool.Exec(ctx, `UPDATE backup_policies SET next_run_at=$2 WHERE id=$1 AND enabled`, id, next)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("备份策略已停用")
	}
	return nil
}

func defaultKind(kind string) string {
	if kind == "" {
		return "local"
	}
	return kind
}

func (db *Store) BackupPolicyForVM(ctx context.Context, hostID, vmName string) (BackupPolicy, error) {
	var policy BackupPolicy
	err := db.pool.QueryRow(ctx, `SELECT id, host_id, vm_name, interval_hours, retain_count, enabled, next_run_at, target_kind, target_ref FROM backup_policies WHERE host_id=$1 AND vm_name=$2`, hostID, vmName).Scan(
		&policy.ID, &policy.HostID, &policy.VMName, &policy.IntervalHours, &policy.RetainCount, &policy.Enabled, &policy.NextRunAt, &policy.TargetKind, &policy.TargetRef)
	return policy, err
}
