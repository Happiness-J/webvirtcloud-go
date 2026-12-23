package web

import (
	"fmt"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

type backupReport struct {
	Chain      string
	Checkpoint string
	Drill      string
	Target     string
}

func buildBackupReport(backups []libvirt.Backup, drills []store.BackupDrill, policy store.BackupPolicy) backupReport {
	report := backupReport{Chain: "检查点链不完整", Checkpoint: "没有检查点", Drill: "没有恢复演练", Target: "未配置目标"}
	if backupChainReady(backups) {
		report.Chain = "检查点链完整"
	}
	if len(backups) > 0 {
		last := backups[len(backups)-1]
		parent := last.Parent
		if parent == "" {
			parent = "链起点"
		}
		report.Checkpoint = fmt.Sprintf("%s，父检查点 %s", last.Name, parent)
	}
	if len(drills) > 0 {
		drill := drills[0]
		report.Drill = fmt.Sprintf("%s · %s · %s", drill.Result, drill.TargetKind, shortChecksum(drill.Checksum))
	}
	if policy.TargetKind != "" {
		report.Target = backupTargetLabel(policy)
	}
	if policy.IntervalHours > 0 {
		report.Target += fmt.Sprintf(" · 每 %d 小时 · 保留 %d 份", policy.IntervalHours, policy.RetainCount)
	}
	return report
}

func shortChecksum(value string) string {
	if len(value) < 12 {
		return value
	}
	return value[:12]
}

func backupTargetLabel(policy store.BackupPolicy) string {
	switch policy.TargetKind {
	case "local":
		return "本机检查点"
	case "nfs":
		label := "NFS"
		if policy.TargetRef != "" {
			label += " · " + policy.TargetRef
		}
		return label
	case "s3":
		label := "对象存储"
		if policy.TargetRef != "" {
			label += " · " + policy.TargetRef
		}
		return label
	default:
		label := policy.TargetKind
		if policy.TargetRef != "" {
			label += " · " + policy.TargetRef
		}
		return label
	}
}
