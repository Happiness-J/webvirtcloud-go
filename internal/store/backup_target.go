package store

import (
	"context"
	"fmt"
	"net/netip"
	"strings"
	"time"
)

func (db *Store) SaveBackupTarget(ctx context.Context, policy BackupPolicy) error {
	if policy.TargetKind == "" {
		policy.TargetKind = "local"
	}
	if err := ValidBackupTarget(policy.TargetKind, policy.TargetRef); err != nil {
		return err
	}
	tag, err := db.pool.Exec(ctx, `UPDATE backup_policies SET target_kind=$3, target_ref=$4 WHERE host_id=$1 AND vm_name=$2`,
		policy.HostID, policy.VMName, policy.TargetKind, policy.TargetRef)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("请先保存定时备份策略")
	}
	return nil
}

func ValidBackupTarget(kind, ref string) error {
	switch kind {
	case "local":
		if ref != "" {
			return fmt.Errorf("本地目标不需要地址")
		}
	case "nfs":
		host, path, ok := strings.Cut(ref, ":")
		if !ok || !validNFSHost(host) || !strings.HasPrefix(path, "/") || strings.Contains(path, "..") {
			return fmt.Errorf("NFS 目标必须是主机:/导出路径")
		}
	case "s3":
		if !strings.HasPrefix(ref, "s3://") || strings.Contains(ref, "..") || strings.ContainsAny(ref, " \t\r\n") {
			return fmt.Errorf("对象存储目标必须是 s3:// 地址")
		}
		if backupTargetHasCredentials(ref) {
			return fmt.Errorf("对象存储地址不能包含访问密钥")
		}
	default:
		return fmt.Errorf("备份目标类型无效")
	}
	if len(ref) > 300 {
		return fmt.Errorf("备份目标过长")
	}
	return nil
}

type BackupDrill struct {
	ID         string
	HostID     string
	VMName     string
	TargetKind string
	TargetRef  string
	Checksum   string
	Result     string
	Note       string
	ActorName  string
	CreatedAt  time.Time
}

func (db *Store) AddBackupDrill(ctx context.Context, drill BackupDrill) error {
	if drill.Result != "passed" && drill.Result != "failed" {
		return fmt.Errorf("演练结果无效")
	}
	if len(drill.Checksum) != 64 {
		return fmt.Errorf("校验值必须是 64 位十六进制摘要")
	}
	for _, ch := range drill.Checksum {
		if (ch < '0' || ch > '9') && (ch < 'a' || ch > 'f') {
			return fmt.Errorf("校验值必须是 64 位十六进制摘要")
		}
	}
	if err := ValidBackupTarget(drill.TargetKind, drill.TargetRef); err != nil && !(drill.TargetKind == "local" && drill.TargetRef == "") {
		return err
	}
	_, err := db.pool.Exec(ctx, `INSERT INTO backup_drills(id,host_id,vm_name,target_kind,target_ref,checksum,result,note,actor_name)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		drill.ID, drill.HostID, drill.VMName, drill.TargetKind, drill.TargetRef, drill.Checksum, drill.Result, drill.Note, drill.ActorName)
	return err
}

func (db *Store) ListBackupDrills(ctx context.Context, hostID, vmName string) ([]BackupDrill, error) {
	rows, err := db.pool.Query(ctx, `SELECT id,host_id,vm_name,target_kind,target_ref,checksum,result,note,actor_name,created_at
		FROM backup_drills WHERE host_id=$1 AND vm_name=$2 ORDER BY created_at DESC LIMIT 20`, hostID, vmName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BackupDrill
	for rows.Next() {
		var item BackupDrill
		if err := rows.Scan(&item.ID, &item.HostID, &item.VMName, &item.TargetKind, &item.TargetRef, &item.Checksum, &item.Result, &item.Note, &item.ActorName, &item.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func validNFSHost(host string) bool {
	if host == "" || strings.Contains(host, "/") {
		return false
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		return ip.IsValid() && !ip.IsUnspecified() && !ip.IsLoopback() && !ip.IsMulticast() && !ip.IsLinkLocalUnicast() && !ip.IsLinkLocalMulticast()
	}
	if len(host) > 253 {
		return false
	}
	for _, label := range strings.Split(host, ".") {
		if label == "" || len(label) > 63 || strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return false
		}
		for _, r := range label {
			if r == '-' || (r >= '0' && r <= '9') || (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') {
				continue
			}
			return false
		}
	}
	return true
}

// backupTargetHasCredentials rejects userinfo and query secrets. The address
// is stored and shown again as a planned copy location, not a credential.
func backupTargetHasCredentials(ref string) bool {
	rest := strings.TrimPrefix(ref, "s3://")
	if rest == "" || strings.Contains(rest, "@") {
		return true
	}
	_, query, ok := strings.Cut(rest, "?")
	if !ok {
		return false
	}
	for _, part := range strings.Split(query, "&") {
		key, _, _ := strings.Cut(part, "=")
		key = strings.ToLower(strings.TrimSpace(key))
		switch key {
		case "access_key", "access_key_id", "secret", "secret_key", "secret_access_key",
			"password", "token", "session_token", "signature", "x-amz-credential",
			"x-amz-security-token", "x-amz-signature":
			return true
		}
	}
	return false
}
