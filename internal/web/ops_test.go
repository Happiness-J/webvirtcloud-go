package web

import (
	"bytes"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

func TestNormalizeBatchVMNames(t *testing.T) {
	got, err := normalizeBatchVMNames([]string{" web-prod ", "", "db", "web-prod"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"web-prod", "db"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("normalizeBatchVMNames() = %#v, want %#v", got, want)
	}
	if _, err := normalizeBatchVMNames([]string{"--connect"}); err == nil {
		t.Fatal("normalizeBatchVMNames accepted an option-like name")
	}
	tooMany := make([]string, 51)
	for i := range tooMany {
		tooMany[i] = "vm-" + string(rune('a'+i%26)) + string(rune('a'+i/26))
	}
	if _, err := normalizeBatchVMNames(tooMany); err == nil {
		t.Fatal("normalizeBatchVMNames accepted more than 50 VMs")
	}
}

func TestBatchActionCompatibility(t *testing.T) {
	tests := []struct {
		action, state string
		want          bool
	}{
		{"start", "shut off", true},
		{"start", "running", false},
		{"shutdown", "running", true},
		{"shutdown", "paused", false},
		{"shutdown", "shut off", false},
		{"reboot", "running", true},
		{"reboot", "paused", false},
		{"reboot", "pmsuspended", false},
		{"reboot", "shutdown", false},
		{"resume", "paused", true},
		{"resume", "running", false},
		{"autostart-on", "shut off", true},
		{"autostart-off", "running", true},
		{"migrate", "running", true},
		{"migrate", "paused", true},
		{"migrate", "shut off", false},
		{"migrate", "shutdown", false},
		{"migrate", "crashed", false},
		{"delete", "shut off", true},
		{"delete", "crashed", true},
		{"delete", "running", false},
		{"delete", "paused", false},
		{"delete", "shutdown", false},
		{"snapshot-delete", "running", true},
		{"backup", "shut off", false},
		{"backup", "running", true},
		{"backup", "paused", true},
		{"backup", "crashed", false},
		{"backup-delete", "shut off", false},
		{"backup-delete", "paused", true},
		{"backup-delete", "running", true},
		{"destroy", "running", false},
	}
	for _, tc := range tests {
		if got := batchActionCompatible(tc.action, tc.state); got != tc.want {
			t.Errorf("batchActionCompatible(%q, %q) = %v, want %v", tc.action, tc.state, got, tc.want)
		}
	}
}

func TestVMResourceArgs(t *testing.T) {
	tests := []struct {
		name, kind, scope, value, state, currentVCPUs string
		maxVCPUs                                      int
		maxVCPUsKnown                                 bool
		maxMemoryKiB                                  uint64
		maxMemoryKnown                                bool
		wantArgs                                      []string
		wantErr                                       bool
	}{
		{name: "cpu config", kind: "cpu", scope: "config", value: "4", state: "shut off", currentVCPUs: "1", maxVCPUsKnown: true, wantArgs: []string{"setvcpus", "vm", "4", "--config"}},
		{name: "cpu above limit", kind: "cpu", scope: "live", value: "8", state: "running", currentVCPUs: "2", maxVCPUs: 4, maxVCPUsKnown: true, wantErr: true},
		{name: "cpu limit unknown", kind: "cpu", scope: "live", value: "2", state: "running", currentVCPUs: "1", wantErr: true},
		{name: "cpu live increase at cap", kind: "cpu", scope: "live", value: "2", state: "running", currentVCPUs: "1", maxVCPUs: 1, maxVCPUsKnown: true, wantErr: true},
		{name: "cpu live increase under cap", kind: "cpu", scope: "live", value: "2", state: "running", currentVCPUs: "1", maxVCPUs: 4, maxVCPUsKnown: true, wantArgs: []string{"setvcpus", "vm", "2", "--live", "--config"}},
		{name: "cpu live unknown current", kind: "cpu", scope: "live", value: "1", state: "running", maxVCPUs: 4, maxVCPUsKnown: true, wantErr: true},
		{name: "memory above limit", kind: "memory", scope: "live", value: "8G", state: "running", maxMemoryKiB: 4 << 20, maxMemoryKnown: true, wantErr: true},
		{name: "memory limit unknown", kind: "memory", scope: "live", value: "1G", state: "running", wantErr: true},
		{name: "cpu live", kind: "cpu", scope: "live", value: "2", state: "running", currentVCPUs: "4", maxVCPUs: 8, maxVCPUsKnown: true, wantArgs: []string{"setvcpus", "vm", "2", "--live", "--config"}},
		{name: "cpu max", kind: "cpu-max", scope: "live", value: "16", state: "shut off", wantArgs: []string{"setvcpus", "vm", "16", "--maximum", "--config"}},
		{name: "memory", kind: "memory", scope: "live", value: "8G", state: "paused", maxMemoryKiB: 8 << 20, maxMemoryKnown: true, wantArgs: []string{"setmem", "vm", "8388608", "--live", "--config"}},
		{name: "live stopped", kind: "memory", scope: "live", value: "8G", state: "shut off", wantErr: true},
		{name: "bad cpu", kind: "cpu", scope: "config", value: "0", state: "shut off", maxVCPUs: 4, maxVCPUsKnown: true, wantErr: true},
		{name: "negative cpu", kind: "cpu", scope: "config", value: "-1", state: "shut off", maxVCPUs: 4, maxVCPUsKnown: true, wantErr: true},
		{name: "huge cpu", kind: "cpu", scope: "config", value: "99999", state: "shut off", maxVCPUs: 4, maxVCPUsKnown: true, wantErr: true},
		{name: "bad memory", kind: "memory", scope: "config", value: "4X", state: "shut off", maxMemoryKiB: 4 << 20, maxMemoryKnown: true, wantErr: true},
		{name: "zero memory", kind: "memory", scope: "config", value: "0", state: "shut off", maxMemoryKiB: 4 << 20, maxMemoryKnown: true, wantErr: true},
		{name: "negative memory", kind: "memory", scope: "config", value: "-1G", state: "shut off", maxMemoryKiB: 4 << 20, maxMemoryKnown: true, wantErr: true},
		{name: "huge memory", kind: "memory", scope: "config", value: "99999T", state: "shut off", maxMemoryKiB: 4 << 20, maxMemoryKnown: true, wantErr: true},
		{name: "too small memory", kind: "memory", scope: "config", value: "32M", state: "running", wantErr: true},
		{name: "unknown kind", kind: "disk", scope: "config", value: "4", state: "running", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			args, _, err := vmResourceArgs(tc.kind, "vm", tc.scope, tc.value, tc.state, tc.currentVCPUs, tc.maxVCPUs, tc.maxVCPUsKnown, tc.maxMemoryKiB, tc.maxMemoryKnown)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("vmResourceArgs() = %#v, nil; want error", args)
				}
				return
			}
			if err != nil || !reflect.DeepEqual(args, tc.wantArgs) {
				t.Fatalf("vmResourceArgs() = %#v, %v; want %#v", args, err, tc.wantArgs)
			}
		})
	}
}

func TestBlockResizeTargetKiB(t *testing.T) {
	tests := []struct {
		name    string
		current uint64
		delta   uint64
		want    uint64
	}{
		// Regression: 40 GiB + 1 GiB must become 43000576 KiB (41 GiB).
		// Passing the byte value straight to virsh blockresize made the
		// disk 41 TiB instead, because blockresize reads the size as KiB.
		{name: "40G plus 1G", current: 40 << 30, delta: 1 << 30, want: 41 << 20},
		{name: "exact KiB", current: 10 << 10, delta: 0, want: 10},
		// 1023+2 bytes is 1025 bytes, which must round up to 2 KiB. Adding the
		// two remainders once and then forgetting the extra 1024 under-sizes
		// the disk by one KiB.
		{name: "remainders cross a KiB", current: 1023, delta: 2, want: 2},
		{name: "rounds up", current: 1025, delta: 0, want: 2},
		{name: "one byte", current: 1, delta: 0, want: 1},
		{name: "zero", current: 0, delta: 0, want: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := blockResizeTargetKiB(tc.current, tc.delta); got != tc.want {
				t.Fatalf("blockResizeTargetKiB(%d, %d) = %d, want %d", tc.current, tc.delta, got, tc.want)
			}
		})
	}
}

func TestBuildOpsVMRows(t *testing.T) {
	domains := []libvirt.Domain{
		{Name: "web", ID: "7", State: "running", Autostart: "enable", VCPUs: 4, UsedMemoryKiB: 1 << 20, MaxMemoryKiB: 4 << 20},
		{Name: "db", State: "shut off", Autostart: "disable", VCPUs: 2, UsedMemoryKiB: 512 << 10, MaxMemoryKiB: 1 << 20},
	}
	stats := []libvirt.DomainResourceStats{{Name: "web", State: "running", BalloonCurrent: 4 << 20, BalloonAvailable: 4 << 20, BalloonUnused: 2 << 20, BalloonMaximum: 4 << 20, CPUTimeNanos: 180000000000}}
	rows := buildOpsVMRows(domains, stats)
	if len(rows) != 2 || rows[0].Name != "db" || rows[1].Name != "web" {
		t.Fatalf("rows = %#v", rows)
	}
	if rows[0].MemoryCurrent != "未报告实际占用" {
		t.Fatalf("stopped row memory = %#v", rows[0])
	}
	if rows[1].VCPU != "4" || rows[1].MemoryCurrent != "2.0 GiB" || rows[1].CPUTime != "3m" || rows[1].Autostart != "enable" {
		t.Fatalf("unexpected web row: %#v", rows[1])
	}
}

func TestReadableStatValue(t *testing.T) {
	if got := readableStatValue("Memory size", "16301972 KiB"); got != "15.5 GiB" {
		t.Fatalf("memory = %q", got)
	}
	if got := readableStatValue("CPU frequency", "3600 MHz"); got != "3.60 GHz" {
		t.Fatalf("cpu = %q", got)
	}
	if got := readableStatValue("CPU(s)", "8"); got != "8" {
		t.Fatalf("count = %q", got)
	}
}

func TestResourceSummary(t *testing.T) {
	got := resourceSummary(map[string]string{"idle": "75.0"}, map[string]string{"total": "8388608 KiB", "free": "4194304 KiB"})
	if got[0].Value != "25.0%" || got[1].Value != "4.0 GiB / 8.0 GiB" {
		t.Fatalf("resource summary = %#v", got)
	}
	partial := resourceSummary(nil, map[string]string{"total": "8388608 KiB"})
	if partial[1].Value != "不可用" || partial[2].Value != "不可用" {
		t.Fatalf("partial memory summary = %#v", partial)
	}
	missing := resourceSummary(nil, nil)
	if missing[0].Value != "不可用" || missing[1].Value != "不可用" || missing[2].Value != "不可用" {
		t.Fatalf("missing summary = %#v", missing)
	}
}

func TestBatchNeedsConfirmation(t *testing.T) {
	confirmed := []string{"shutdown", "reboot", "suspend", "migrate", "delete", "snapshot-delete", "backup-delete"}
	direct := []string{"start", "resume", "autostart-on", "autostart-off", "snapshot", "backup"}
	for _, action := range confirmed {
		if !batchNeedsConfirmation(action) {
			t.Errorf("batchNeedsConfirmation(%q) = false", action)
		}
	}
	for _, action := range direct {
		if batchNeedsConfirmation(action) {
			t.Errorf("batchNeedsConfirmation(%q) = true", action)
		}
	}
}

func TestOpsBatchHintMatchesConfirmation(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "ops", CSRF: "csrf", User: &store.User{Role: "admin"}, Data: map[string]any{
		"Host":         store.Host{ID: "host", Name: "compute", Enabled: true, CreatedAt: time.Unix(1, 0)},
		"ResourceRows": []opsVMView{{Name: "web", State: "running", Autostart: "enable", VCPU: "1", MemoryCurrent: "-", MemoryMaximum: "-", CPUTime: "-"}},
		"Tags":         map[string][]string{},
	}}
	var rendered strings.Builder
	if err := templates["ops"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{
		"关机、重启、挂起、热迁移或删除时勾选确认",
		"一台没有授权时整批不会提交。",
		"提交到一半失败时，已入队的任务不会撤回",
		`data-confirm="将对已勾选的虚拟机批量提交任务。关机、重启、挂起、热迁移和删除会影响业务可用性，确定继续吗？"`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("ops batch confirmation missing %q", want)
		}
	}
	if strings.Contains(body, "热迁移可以直接提交") {
		t.Fatal("ops still says live migration can be submitted without confirmation")
	}
	source, err := os.ReadFile("ops.go")
	if err != nil {
		t.Fatal(err)
	}
	grant := bytes.Index(source, []byte("无法核对虚拟机授权，批量操作未提交"))
	snapshotOnly := bytes.Index(source, []byte(`if action == "snapshot"`))
	if grant < 0 || snapshotOnly < 0 || grant > snapshotOnly {
		t.Fatal("batch VM grant check still applies only to snapshots")
	}
	if bytes.Contains(source, []byte("failures++")) {
		t.Fatal("batch enqueue still skips a VM and continues after a failure")
	}
	if !bytes.Contains(source, []byte("批量关机、重启、挂起、热迁移、删除虚拟机、删除快照或删除备份需要显式确认")) {
		t.Fatal("batch confirmation error still omits delete, snapshot delete, and backup delete")
	}
	if bytes.Contains(source, []byte("批量关机、重启或挂起需要显式确认")) {
		t.Fatal("old batch confirmation error remains")
	}
}

func TestBatchMutationStopsBeforeUnassignedVM(t *testing.T) {
	access := []store.VMAccess{{HostID: "host-a", VMName: "web"}}
	names := []string{"web", "db"}
	if !batchVMsGranted("host-a", names[:1], access) {
		t.Fatal("assigned VM was rejected before a batch change")
	}
	if batchVMsGranted("host-a", names, access) {
		t.Fatal("batch change continued onto an unassigned VM")
	}
	if !batchVMsGranted("host-b", names, access) {
		t.Fatal("host without VM assignments was rejected")
	}
	if !batchVMsGranted("host-a", names, nil) {
		t.Fatal("account without VM assignments was rejected")
	}
}

func TestBatchSnapshotRejectsNameBeforeQueue(t *testing.T) {
	existing := []libvirt.Snapshot{{Name: "clean"}, {Name: "batch"}}
	for _, raw := range []string{"", "batch", "clean", "  clean  "} {
		name, err := batchSnapshotName(raw)
		if err != nil {
			t.Fatalf("batchSnapshotName(%q) error = %v", raw, err)
		}
		if !batchSnapshotTaken(existing, name) {
			t.Fatalf("batch snapshot %q was treated as new", raw)
		}
	}
	name, err := batchSnapshotName("nightly")
	if err != nil || batchSnapshotTaken(existing, name) {
		t.Fatal("unused snapshot name was treated as existing")
	}
	if _, err := batchSnapshotName("-batch"); err == nil {
		t.Fatal("option-like batch snapshot name was accepted")
	}
	if _, err := batchSnapshotName("batch/child"); err == nil {
		t.Fatal("path-like batch snapshot name was accepted")
	}
}

func TestBatchDeleteSnapshotAndBackupArgs(t *testing.T) {
	deleteArgs, destructive, err := batchArgs("delete", "web", "", "")
	if err != nil || !destructive || len(deleteArgs) != 5 || deleteArgs[0] != "undefine" || deleteArgs[1] != "web" || deleteArgs[2] != "--snapshots-metadata" || deleteArgs[3] != "--checkpoints-metadata" || deleteArgs[4] != "--nvram" {
		t.Fatalf("batch delete args = %#v destructive=%v err=%v", deleteArgs, destructive, err)
	}
	snapArgs, _, err := batchArgs("snapshot-delete", "web", "nightly", "")
	if err != nil || len(snapArgs) != 3 || snapArgs[0] != "snapshot-delete" || snapArgs[2] != "nightly" {
		t.Fatalf("batch snapshot delete args = %#v err=%v", snapArgs, err)
	}
	backupArgs, _, err := batchArgs("backup", "web", "nightly", "")
	if err != nil || len(backupArgs) != 4 || backupArgs[0] != "checkpoint-create-as" || backupArgs[3] != "nightly" {
		t.Fatalf("batch backup args = %#v err=%v", backupArgs, err)
	}
	removeArgs, _, err := batchArgs("backup-delete", "web", "nightly", "")
	if err != nil || len(removeArgs) != 3 || removeArgs[0] != "checkpoint-delete" || removeArgs[2] != "nightly" {
		t.Fatalf("batch backup delete args = %#v err=%v", removeArgs, err)
	}
	if _, _, err := batchArgs("backup", "web", "-nightly", ""); err == nil {
		t.Fatal("option-like batch backup name was accepted")
	}
	parent := []libvirt.Snapshot{{Name: "base"}, {Name: "nightly", Parent: "base"}}
	if err := snapshotDeleteError(parent, "base"); err == nil {
		t.Fatal("batch snapshot delete accepted a parent that still has a child")
	}
	if err := snapshotDeleteError(parent, "nightly"); err != nil {
		t.Fatal(err)
	}
	chain := []libvirt.Backup{{Name: "base"}, {Name: "nightly", Parent: "base"}}
	if !knownCheckpoint(chain, "nightly") {
		t.Fatal("existing checkpoint was treated as missing")
	}
	if !knownCheckpoint(chain, "base") {
		t.Fatal("batch backup delete lost the parent checkpoint")
	}
}

func TestBatchMigrateRejectsBadTarget(t *testing.T) {
	for _, target := range []string{"", "qemu:///system", "qemu+tcp://host/system", "qemu+ssh://host/system extra"} {
		if _, _, err := batchArgs("migrate", "web", "", target); err == nil {
			t.Fatalf("batch migrate accepted %q", target)
		}
	}
	args, destructive, err := batchArgs("migrate", "web", "", "qemu+ssh://host/system")
	if err != nil || !destructive || len(args) != 4 || args[3] != "qemu+ssh://host/system" {
		t.Fatalf("batch migrate args = %#v destructive=%v err=%v", args, destructive, err)
	}
}
