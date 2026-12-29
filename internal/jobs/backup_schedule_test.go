package jobs

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"io"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"webvirtcloud-go/internal/command"
	"webvirtcloud-go/internal/config"
	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/secret"
	"webvirtcloud-go/internal/store"
)

func TestScheduledCheckpointArgsOmitRetain(t *testing.T) {
	got := scheduledCheckpointArgs("web", "auto-20261221-180000")
	want := "checkpoint-create-as web --name auto-20261221-180000"
	if join(got) != want {
		t.Fatalf("args = %q", join(got))
	}
}

func TestCheckpointPruneKeepsNewestChain(t *testing.T) {
	items := []checkpointNode{
		{Name: "root", Created: "2026-12-21 01:00:00 +0800"},
		{Name: "child", Created: "2026-12-21 02:00:00 +0800", Parent: "root"},
		{Name: "newest", Created: "2026-12-21 03:00:00 +0800", Parent: "child"},
	}
	got := checkpointNamesToPrune(items, 2)
	if join(got) != "root" {
		t.Fatalf("prune = %#v, want oldest parent after its child is kept", got)
	}
	if checkpointNamesToPrune(items, 3) != nil {
		t.Fatal("retention equal to the chain deleted a checkpoint")
	}
	if checkpointNamesToPrune(items, 0) != nil {
		t.Fatal("invalid retention deleted a checkpoint")
	}
}

func TestCheckpointPruneDeletesChildrenBeforeParents(t *testing.T) {
	items := []checkpointNode{
		{Name: "old", Created: "2026-12-21 01:00:00 +0800"},
		{Name: "middle", Created: "2026-12-21 02:00:00 +0800", Parent: "old"},
		{Name: "new", Created: "2026-12-21 03:00:00 +0800", Parent: "middle"},
	}
	got := checkpointNamesToPrune(items, 1)
	if join(got) != "middle old" {
		t.Fatalf("prune = %#v, want child before parent", got)
	}
}

func TestCheckpointPruneUsesListedOrderWhenTimesMatch(t *testing.T) {
	items := []checkpointNode{
		{Name: "first", Created: "2026-12-21 01:00:00 +0800"},
		{Name: "second", Created: "2026-12-21 01:00:00 +0800"},
		{Name: "third", Created: "2026-12-21 01:00:00 +0800"},
	}
	got := checkpointNamesToPrune(items, 1)
	if join(got) != "first second" {
		t.Fatalf("prune = %#v", got)
	}
}

func TestCheckpointPruneKeepsParentOfRetainedChild(t *testing.T) {
	items := []checkpointNode{
		{Name: "old", Created: "2026-12-21 01:00:00 +0800"},
		{Name: "kept", Created: "2026-12-21 04:00:00 +0800", Parent: "old"},
		{Name: "other", Created: "2026-12-21 02:00:00 +0800", Parent: "old"},
		{Name: "sibling", Created: "2026-12-21 03:00:00 +0800"},
	}
	got := checkpointNamesToPrune(items, 1)
	if join(got) != "other sibling" {
		t.Fatalf("prune = %#v, want the unretained child before the unrelated checkpoint, never the shared parent", got)
	}
}

func TestCheckpointsFromParentTable(t *testing.T) {
	rows := [][]string{{"cp-a", "2026-12-21 01:00:00 +0800", ""}, {"cp-b", "2026-12-21 01:01:00 +0800", "cp-a"}}
	got := checkpointsFromTable(rows)
	if len(got) != 2 || got[1].Parent != "cp-a" || got[0].Parent != "" || got[0].Created == "" {
		t.Fatalf("parsed = %#v", got)
	}
}

func join(values []string) string {
	out := ""
	for i, value := range values {
		if i > 0 {
			out += " "
		}
		out += value
	}
	return out
}

func TestInactiveCheckpointFailureNotes(t *testing.T) {
	deleteNote := commandFailureNote("virsh", []string{"checkpoint-delete", "web", "cp-keep"}, "error: Operation not supported: cannot delete checkpoint for inactive domain")
	if !strings.Contains(deleteNote, "已关闭") || !strings.Contains(deleteNote, "保持原样") {
		t.Fatalf("delete note = %q", deleteNote)
	}
	createNote := commandFailureNote("virsh", []string{"checkpoint-create-as", "web", "--name", "cp-a"}, "error: Operation not supported: cannot create checkpoint for inactive domain")
	if !strings.Contains(createNote, "已关闭") || !strings.Contains(createNote, "没有被修改") {
		t.Fatalf("create note = %q", createNote)
	}
	chineseInactive := commandFailureNote("virsh", []string{"checkpoint-create-as", "web", "--name", "cp-a"}, "error: 操作不被支持：无法为不活跃的域创建检查点")
	if !strings.Contains(chineseInactive, "已关闭") || !strings.Contains(chineseInactive, "没有被修改") {
		t.Fatalf("chinese inactive note = %q", chineseInactive)
	}
	if commandFailureNote("virsh", []string{"shutdown", "web"}, "cannot delete checkpoint for inactive domain") != "" {
		t.Fatal("checkpoint wording leaked onto another command")
	}
	duplicate := commandFailureNote("virsh", []string{"checkpoint-create-as", "web", "--name", "cp-a"}, "error: operation failed: domain moment cp-a already exists")
	if !strings.Contains(duplicate, "同名检查点已经存在") || !strings.Contains(duplicate, "没有被修改") {
		t.Fatalf("duplicate checkpoint note = %q", duplicate)
	}
	chineseCheckpoint := commandFailureNote("virsh", []string{"checkpoint-create-as", "web", "--name", "cp-a"}, "error: 操作失败: 检查点 cp-a 已存在")
	if !strings.Contains(chineseCheckpoint, "同名检查点已经存在") {
		t.Fatalf("chinese duplicate checkpoint note = %q", chineseCheckpoint)
	}
	if commandFailureNote("virsh", []string{"checkpoint-delete", "web", "cp-a"}, "domain moment cp-a already exists") != "" {
		t.Fatal("duplicate checkpoint note applied to delete")
	}
}

func TestSnapshotRevertFailureNote(t *testing.T) {
	got := commandFailureNote("virsh", []string{"snapshot-revert", "web", "base"}, "error: An error occurred, but the cause is unknown")
	if !strings.Contains(got, "检查点") || !strings.Contains(got, "保持恢复前") {
		t.Fatalf("note = %q", got)
	}
	if commandFailureNote("virsh", []string{"snapshot-delete", "web", "base"}, "cause is unknown") != "" {
		t.Fatal("note applied to a different action")
	}
	inactive := commandFailureNote("virsh", []string{"snapshot-delete", "web", "middle"}, "error: unsupported configuration: deletion of non-leaf external snapshot that is not in active chain is not supported")
	if !strings.Contains(inactive, "不是最外层") || !strings.Contains(inactive, "没有被删除") {
		t.Fatalf("inactive external delete note = %q", inactive)
	}
	if commandFailureNote("virsh", []string{"snapshot-revert", "web", "middle"}, "deletion of non-leaf external snapshot that is not in active chain is not supported") != "" {
		t.Fatal("external delete note applied to revert")
	}
	if commandFailureNote("virsh", []string{"snapshot-revert", "web", "missing"}, "Domain snapshot not found") != "" {
		t.Fatal("specific libvirt error was replaced")
	}
	bitmap := commandFailureNote("virsh", []string{"snapshot-revert", "web", "base"}, "error: operation failed: load of internal snapshot failed: Device has active dirty bitmaps")
	if !strings.Contains(bitmap, "检查点位图") || !strings.Contains(bitmap, "保持恢复前") {
		t.Fatalf("bitmap revert note = %q", bitmap)
	}
	if commandFailureNote("virsh", []string{"snapshot-delete", "web", "base"}, "Device has active dirty bitmaps") != "" {
		t.Fatal("bitmap note applied to delete")
	}
	duplicateSnap := commandFailureNote("virsh", []string{"snapshot-create-as", "web", "base"}, "error: operation failed: domain moment base already exists")
	if !strings.Contains(duplicateSnap, "同名快照已经存在") || !strings.Contains(duplicateSnap, "没有被修改") {
		t.Fatalf("duplicate snapshot note = %q", duplicateSnap)
	}
	chinese := commandFailureNote("virsh", []string{"snapshot-create-as", "web", "base"}, "error: 操作失败: 时域 base 已存在")
	if !strings.Contains(chinese, "同名快照已经存在") || !strings.Contains(chinese, "没有被修改") {
		t.Fatalf("chinese duplicate snapshot note = %q", chinese)
	}
	if commandFailureNote("virsh", []string{"snapshot-delete", "web", "base"}, "domain moment base already exists") != "" {
		t.Fatal("duplicate snapshot note applied to delete")
	}
	if commandFailureNote("virsh", []string{"snapshot-create-as", "web", "base"}, "error: internal error: something else") != "" {
		t.Fatal("unrelated snapshot create error was replaced")
	}
	freeze := commandFailureNote("virsh", []string{"domfsfreeze", "web"}, "error: Unable to freeze filesystems\nerror: Guest agent is not responding: QEMU guest agent is not connected")
	if !strings.Contains(freeze, "冻结失败") || !strings.Contains(freeze, "客户机代理没有响应") || strings.Contains(freeze, "解冻失败") {
		t.Fatalf("freeze note = %q", freeze)
	}
	thaw := commandFailureNote("virsh", []string{"domfsthaw", "web"}, "error: Guest agent is not connected")
	if !strings.Contains(thaw, "解冻失败") || !strings.Contains(thaw, "没有被解冻") {
		t.Fatalf("thaw note = %q", thaw)
	}
	chineseFreeze := commandFailureNote("virsh", []string{"domfsfreeze", "web"}, "错误：虚拟机代理不响应：QEMU 客户机代理未连接")
	if !strings.Contains(chineseFreeze, "冻结失败") || !strings.Contains(chineseFreeze, "客户机代理没有响应") || strings.Contains(chineseFreeze, "虚拟机代理不响应") {
		t.Fatalf("chinese freeze note = %q", chineseFreeze)
	}
	if commandFailureNote("virsh", []string{"domfsfreeze", "web"}, "错误：客户机代理命令失败：内部错误") != "" {
		t.Fatal("an unrelated guest-agent failure was treated as no response")
	}
	memory := commandFailureNote("virsh", []string{"setmem", "web", "2097152", "--live", "--config"}, "error: invalid argument: cannot set memory higher than max memory")
	if !strings.Contains(memory, "最大内存") || !strings.Contains(memory, "关机") {
		t.Fatalf("memory note = %q", memory)
	}
	cpu := commandFailureNote("virsh", []string{"setvcpus", "web", "2", "--maximum", "--config"}, "error: invalid argument: CPU topology doesn't match the desired vcpu count")
	if !strings.Contains(cpu, "拓扑") || !strings.Contains(cpu, "上限") {
		t.Fatalf("cpu note = %q", cpu)
	}
	duplicate := commandFailureNote("virt-install", []string{"--name", "web"}, "ERROR Domain 'web' already exists")
	if !strings.Contains(duplicate, "同名") {
		t.Fatalf("duplicate note = %q", duplicate)
	}
	if commandFailureNote("virsh", []string{"--name", "web"}, "already exists") != "" {
		t.Fatal("duplicate note applied without virt-install")
	}
	if commandFailureNote("virt-install", []string{"--name", "web"}, "ERROR internal error: something else") != "" {
		t.Fatal("unrelated virt-install error was replaced")
	}
}

func TestLibvirtCommandFailureNoteIsActionable(t *testing.T) {
	missing := commandFailureNote("virsh", []string{"dominfo", "missing"}, "error: failed to get domain 'missing'")
	if !strings.Contains(missing, "没有找到") || !strings.Contains(missing, "没有被修改") {
		t.Fatalf("missing domain note = %q", missing)
	}
	needsName := commandFailureNote("virsh", []string{"domstate", "--reason"}, "error: command 'domstate' requires <domain> option")
	if !strings.Contains(needsName, "缺少虚拟机名称") || strings.Contains(needsName, "<domain>") {
		t.Fatalf("missing name note = %q", needsName)
	}
	stopped := commandFailureNote("virsh", []string{"shutdown", "web"}, "error: Requested operation is not valid: domain is not running")
	if !strings.Contains(stopped, "没有在运行") || !strings.Contains(stopped, "先启动") {
		t.Fatalf("stopped note = %q", stopped)
	}
	running := commandFailureNote("virsh", []string{"start", "web"}, "error: domain is already active")
	if !strings.Contains(running, "已经在运行") {
		t.Fatalf("running note = %q", running)
	}
	chineseStopped := commandFailureNote("virsh", []string{"shutdown", "web"}, "错误：所需操作无效：没有关闭域")
	if !strings.Contains(chineseStopped, "没有在运行") || !strings.Contains(chineseStopped, "先启动") || strings.Contains(chineseStopped, "所需操作无效") {
		t.Fatalf("chinese stopped note = %q", chineseStopped)
	}
	chineseRunning := commandFailureNote("virsh", []string{"start", "web"}, "错误：域正在运行中")
	if !strings.Contains(chineseRunning, "已经在运行") || strings.Contains(chineseRunning, "域正在运行中") {
		t.Fatalf("chinese running note = %q", chineseRunning)
	}
	if commandFailureNote("virsh", []string{"version"}, "Using library: libvirt 12.0.0") != "" {
		t.Fatal("successful output was treated as a failure")
	}
}

func TestInstallFailureNotesDuplicateName(t *testing.T) {
	got := commandFailureNote("virt-install", []string{"--name", "web", "--import"}, "ERROR    Guest name 'web' is already in use.\nDomain installation does not appear to have been successful.")
	if !strings.Contains(got, "同名虚拟机已存在") || !strings.Contains(got, "没有被修改") {
		t.Fatalf("duplicate install = %q", got)
	}
	legacy := commandFailureNote("virt-install", []string{"--name", "web"}, "ERROR    Domain already exists")
	if !strings.Contains(legacy, "同名虚拟机已存在") {
		t.Fatalf("legacy install = %q", legacy)
	}
	if commandFailureNote("virt-install", []string{"--name", "web"}, "ERROR    internal failure") != "" {
		t.Fatal("unrelated install failure was rewritten")
	}
}

func TestCloneFailureNotesNameAndSpace(t *testing.T) {
	duplicate := commandFailureNote("virt-clone", []string{"--original", "web", "--name", "web-2", "--auto-clone"}, "ERROR    Invalid name for new guest: Guest name 'web-2' is already in use.")
	if !strings.Contains(duplicate, "这个名称已经有虚拟机") || !strings.Contains(duplicate, "没有被修改") {
		t.Fatalf("duplicate = %q", duplicate)
	}
	space := commandFailureNote("virt-clone", []string{"--original", "web", "--name", "web-2", "--auto-clone"}, "ERROR    No space left on device")
	if !strings.Contains(space, "磁盘空间不足") || !strings.Contains(space, "新磁盘没有创建") || !strings.Contains(space, "没有被修改") {
		t.Fatalf("space = %q", space)
	}
	if strings.Contains(space, "没有复制完") {
		t.Fatal("space note claims a partial copy")
	}
	pool := commandFailureNote("virt-clone", []string{"--original", "web", "--name", "web-2", "--auto-clone"}, "ERROR    There is not enough free space on the storage pool to create the volume.")
	if !strings.Contains(pool, "新磁盘没有创建") || strings.Contains(pool, "没有复制完") {
		t.Fatalf("pool = %q", pool)
	}
	capacity := commandFailureNote("virt-clone", []string{"--original", "web", "--name", "web-2", "--auto-clone"}, "ERROR    The requested volume capacity will exceed the available pool space when the volume is fully allocated.")
	if !strings.Contains(capacity, "磁盘空间不足") || !strings.Contains(capacity, "新磁盘没有创建") {
		t.Fatalf("capacity = %q", capacity)
	}
	if commandFailureNote("virt-clone", []string{"--original", "web", "--name", "web-2", "--auto-clone"}, "ERROR internal error: something else") != "" {
		t.Fatal("unrelated clone failure was rewritten")
	}
}

func TestDHCPHostFailureNotes(t *testing.T) {
	inactive := commandFailureNote("virsh", []string{"net-update", "lab", "add", "ip-dhcp-host", "<host mac='52:54:00:aa:bb:cc' ip='192.0.2.40'/>", "--config", "--live"}, "error: Requested operation is not valid: network is not running")
	if !strings.Contains(inactive, "虚拟网络未激活") || !strings.Contains(inactive, "没有添加") || !strings.Contains(inactive, "没有被修改") || strings.Contains(inactive, "52:54:00") {
		t.Fatalf("inactive add = %q", inactive)
	}
	duplicate := commandFailureNote("virsh", []string{"net-update", "lab", "add", "ip-dhcp-host", "<host mac='52:54:00:aa:bb:cc' ip='192.0.2.41'/>", "--config"}, "error: Requested operation is not valid: there is an existing dhcp host entry in network 'lab' that matches \"<host mac='52:54:00:aa:bb:cc' ip='192.0.2.41'/>\"")
	if !strings.Contains(duplicate, "已经有静态租约") || !strings.Contains(duplicate, "没有被修改") || strings.Contains(duplicate, "192.0.2.41") || strings.Contains(duplicate, "lab") {
		t.Fatalf("duplicate = %q", duplicate)
	}
	missing := commandFailureNote("virsh", []string{"net-update", "lab", "delete", "ip-dhcp-host", "<host mac='52:54:00:aa:bb:99' ip='192.0.2.49'/>", "--config"}, "error: Requested operation is not valid: couldn't locate a matching dhcp host entry in network 'lab'")
	if !strings.Contains(missing, "没有找到") || !strings.Contains(missing, "其他静态租约") || strings.Contains(missing, "192.0.2.49") {
		t.Fatalf("missing = %q", missing)
	}
	stoppedDelete := commandFailureNote("virsh", []string{"net-update", "lab", "delete", "ip-dhcp-host", "<host mac='52:54:00:aa:bb:cc' ip='192.0.2.40'/>", "--live"}, "error: Requested operation is not valid: network is not running")
	if !strings.Contains(stoppedDelete, "没有删除") || !strings.Contains(stoppedDelete, "未激活") {
		t.Fatalf("stopped delete = %q", stoppedDelete)
	}
	if commandFailureNote("virsh", []string{"net-update", "lab", "add", "ip-dhcp-range", "<range start='192.0.2.20' end='192.0.2.80'/>"}, "error: network is not running") != "" {
		t.Fatal("dhcp host note applied to a range update")
	}
	if commandFailureNote("virsh", []string{"net-update", "lab", "add", "ip-dhcp-host", "<host mac='52:54:00:aa:bb:cc' ip='192.0.2.40'/>"}, "error: internal error: something else") != "" {
		t.Fatal("unrelated dhcp host failure was rewritten")
	}
}

func TestVolumeSpaceFailureNote(t *testing.T) {
	got := commandFailureNote("virsh", []string{"vol-create", "tiny", "/dev/stdin"}, "error: cannot allocate 8388608 bytes in file '/pools/tiny/toobig': No space left on device")
	if !strings.Contains(got, "存储空间不足") || !strings.Contains(got, "没有被删除") {
		t.Fatalf("note = %q", got)
	}
	if strings.Contains(got, "/pools/tiny/toobig") {
		t.Fatal("note repeated the volume path")
	}
	resize := commandFailureNote("virsh", []string{"vol-resize", "--pool", "tiny", "data", "8M"}, "error: cannot allocate 8388608 bytes: Not enough free space")
	if !strings.Contains(resize, "没有创建或调整完成") {
		t.Fatalf("resize = %q", resize)
	}
	if commandFailureNote("virsh", []string{"vol-delete", "--pool", "tiny", "data"}, "No space left on device") != "" {
		t.Fatal("space note applied to volume delete")
	}
	if commandFailureNote("virsh", []string{"vol-create", "tiny", "/dev/stdin"}, "error: internal error: something else") != "" {
		t.Fatal("unrelated volume failure was rewritten")
	}
	duplicate := commandFailureNote("virsh", []string{"vol-create", "images", "/dev/stdin"}, "error: Failed to create vol from /dev/stdin\nerror: storage volume 'disk' exists already")
	if !strings.Contains(duplicate, "同名卷已经存在") || !strings.Contains(duplicate, "没有被修改") || strings.Contains(duplicate, "disk") {
		t.Fatalf("duplicate = %q", duplicate)
	}
	inactive := commandFailureNote("virsh", []string{"vol-create", "images", "/dev/stdin"}, "error: Requested operation is not valid: storage pool 'images' is not active")
	if !strings.Contains(inactive, "存储池未激活") || !strings.Contains(inactive, "没有新卷留下") || strings.Contains(inactive, "images") {
		t.Fatalf("inactive = %q", inactive)
	}
	missing := commandFailureNote("virsh", []string{"pool-start", "images"}, "error: cannot open directory '/var/lib/libvirt/images': No such file or directory")
	if !strings.Contains(missing, "目标目录不存在") || !strings.Contains(missing, "定义还在") || strings.Contains(missing, "/var/lib") {
		t.Fatalf("missing = %q", missing)
	}
	denied := commandFailureNote("virsh", []string{"pool-start", "images"}, "error: cannot open directory '/var/lib/libvirt/images': Permission denied")
	if !strings.Contains(denied, "没有权限") || !strings.Contains(denied, "定义还在") || strings.Contains(denied, "/var/lib") {
		t.Fatalf("denied = %q", denied)
	}
	if commandFailureNote("virsh", []string{"pool-start", "images"}, "error: internal error: something else") != "" {
		t.Fatal("unrelated pool start was rewritten")
	}
}

func TestNetworkDefineFailureNote(t *testing.T) {
	duplicate := commandFailureNote("virsh", []string{"net-define", "/dev/stdin"}, "error: operation failed: network 'default' already exists with uuid 11111111-2222-3333-4444-555555555555")
	if !strings.Contains(duplicate, "同名网络已经存在") || !strings.Contains(duplicate, "没有被修改") {
		t.Fatalf("duplicate=%q", duplicate)
	}
	chinese := commandFailureNote("virsh", []string{"net-define", "/dev/stdin"}, "error: 操作失败: 网络 default 已存在")
	if !strings.Contains(chinese, "同名网络已经存在") {
		t.Fatalf("chinese=%q", chinese)
	}
	if commandFailureNote("virsh", []string{"net-start", "default"}, "error: network 'default' already exists") != "" {
		t.Fatal("start reused the define note")
	}
	if commandFailureNote("virsh", []string{"net-define", "/dev/stdin"}, "error: internal error: something else") != "" {
		t.Fatal("unrelated define failure explained as a duplicate")
	}
}

func TestPruneRejectsCheckpointNamesOutsideTheJobPolicy(t *testing.T) {
	for _, name := range []string{"--metadata", "../cp", ""} {
		args := []string{"checkpoint-delete", "web", name}
		if _, err := command.JobMinimumRole("vm-action", "virsh", args); err == nil {
			t.Fatalf("checkpoint prune accepted %q", name)
		}
	}
	if _, err := command.JobMinimumRole("vm-action", "virsh", []string{"checkpoint-delete", "web", "auto-20261221-180000"}); err != nil {
		t.Fatal(err)
	}
}

func TestScheduledSnapshotUsesDueInstantAndDedupe(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}
	due := time.Date(2026, 12, 25, 9, 0, 0, 0, loc)
	item := store.VMSchedule{ID: "sched-1", VMName: "web", Kind: "snapshot", RetainCount: 3, NextRunAt: due}
	args, label, kind, err := scheduleJob(item, due)
	if err != nil || kind != "vm-action" || label != "定时快照 web · 保留 3" || strings.Join(args, " ") != "snapshot-create-as web auto-20261225-010000" {
		t.Fatalf("snapshot job = %#v %q %s %v", args, label, kind, err)
	}
	again, _, _, againErr := scheduleJob(item, due)
	if againErr != nil || strings.Join(again, " ") != strings.Join(args, " ") {
		t.Fatalf("same due instant changed name: %#v %v", again, againErr)
	}
	power := store.VMSchedule{Kind: "power", VMName: "web", PowerAction: "shutdown"}
	args, label, kind, err = scheduleJob(power, due)
	if err != nil || kind != "vm-action" || label != "定时电源 web" || strings.Join(args, " ") != "shutdown web" {
		t.Fatalf("power job = %#v %q %s %v", args, label, kind, err)
	}
}

func TestScheduleJobRejectsPowerActionsOutsideStartAndShutdown(t *testing.T) {
	due := time.Date(2026, 12, 25, 1, 0, 0, 0, time.UTC)
	for _, action := range []string{"destroy", "undefine", "reboot", "suspend", "start --paused", ""} {
		item := store.VMSchedule{Kind: "power", VMName: "web", PowerAction: action, NextRunAt: due}
		if _, _, _, err := scheduleJob(item, due); err == nil {
			t.Fatalf("scheduled power accepted %q", action)
		}
	}
	item := store.VMSchedule{Kind: "power", VMName: "web", PowerAction: "start", NextRunAt: due}
	args, _, _, err := scheduleJob(item, due)
	if err != nil || strings.Join(args, " ") != "start web" {
		t.Fatalf("start = %#v %v", args, err)
	}
}

func TestScheduledBackupRecordsFailureWhenGuestIsShutOff(t *testing.T) {
	db := newScheduleTestStore(t)
	ctx := context.Background()
	cipher, err := secret.New(bytes.Repeat([]byte{0x42}, 32))
	if err != nil {
		t.Fatal(err)
	}
	db.SetCipher(cipher)
	sealed, err := cipher.SealFor("host:host-1", "qemu:///system")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.CreateHost(ctx, store.Host{ID: "host-1", Name: "lab", URICiphertext: sealed, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	due := time.Now().Add(-time.Minute).Truncate(time.Second)
	if err := db.SaveBackupPolicy(ctx, store.BackupPolicy{
		ID: "backup-1", HostID: "host-1", VMName: "test1", IntervalHours: 1, RetainCount: 2,
		Enabled: true, NextRunAt: due, TargetKind: "local",
	}); err != nil {
		t.Fatal(err)
	}
	runner := shutdownProbeRunner(t, "#!/bin/sh\nprintf 'State: shut off\\n'\nexit 0\n")
	w := &Worker{store: db, cipher: cipher, runner: runner, log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	w.enqueueDueBackups(ctx)
	w.enqueueDueBackups(ctx)
	jobs, err := db.ListJobs(ctx, "system:backup", true, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 1 {
		t.Fatalf("jobs = %d, want one visible failure", len(jobs))
	}
	if jobs[0].Status != "failed" || jobs[0].Kind != "backup-policy" {
		t.Fatalf("job = %+v", jobs[0])
	}
	if !strings.Contains(jobs[0].Error, "没有创建") || !strings.Contains(jobs[0].Error, "shut off") {
		t.Fatalf("error = %q", jobs[0].Error)
	}
	saved, err := db.BackupPolicyForVM(ctx, "host-1", "test1")
	if err != nil {
		t.Fatal(err)
	}
	if !saved.NextRunAt.Equal(due) {
		t.Fatalf("next run moved from %s to %s", due, saved.NextRunAt)
	}
	ready := shutdownProbeRunner(t, "#!/bin/sh\nif [ \"$1\" = checkpoint-create-as ]; then printf 'Domain checkpoint created\\n'; exit 0; fi\nprintf 'State: running\\n'\nexit 0\n")
	w.runner = ready
	w.enqueueDueBackups(ctx)
	jobs, err = db.ListJobs(ctx, "system:backup", true, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 1 || jobs[0].Status != "queued" {
		t.Fatalf("ready jobs = %#v", jobs)
	}
	saved, err = db.BackupPolicyForVM(ctx, "host-1", "test1")
	if err != nil {
		t.Fatal(err)
	}
	if !saved.NextRunAt.After(time.Now()) {
		t.Fatalf("ready schedule stayed due at %s", saved.NextRunAt)
	}
}

func TestScheduledPowerSkipsStartWhenGuestIsAlreadyRunning(t *testing.T) {
	db := newScheduleTestStore(t)
	ctx := context.Background()
	cipher, err := secret.New(bytes.Repeat([]byte{0x5a}, 32))
	if err != nil {
		t.Fatal(err)
	}
	db.SetCipher(cipher)
	sealed, err := cipher.SealFor("host:host-1", "qemu:///system")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.CreateHost(ctx, store.Host{ID: "host-1", Name: "lab", URICiphertext: sealed, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	due := time.Now().Add(-time.Minute)
	if err := db.SaveVMSchedule(ctx, store.VMSchedule{
		HostID: "host-1", VMName: "test1", Kind: "power", IntervalHours: 24,
		RetainCount: 1, PowerAction: "start", Enabled: true, NextRunAt: due,
	}); err != nil {
		t.Fatal(err)
	}
	runner := shutdownProbeRunner(t, "#!/bin/sh\nprintf 'State: running\\n'\nexit 0\n")
	w := &Worker{store: db, cipher: cipher, runner: runner, log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	w.enqueueDueVMSchedules(ctx)
	jobs, err := db.ListJobs(ctx, "system:schedule", true, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 0 {
		t.Fatalf("queued %d jobs for an already running guest", len(jobs))
	}
	saved, err := db.VMScheduleForVM(ctx, "host-1", "test1", "power")
	if err != nil {
		t.Fatal(err)
	}
	if !saved.NextRunAt.After(time.Now()) {
		t.Fatalf("schedule stayed due at %s", saved.NextRunAt)
	}
	shutoff := shutdownProbeRunner(t, "#!/bin/sh\nprintf 'State: shut off\\n'\nexit 0\n")
	again := time.Now().Add(-time.Minute)
	if err := db.SaveVMSchedule(ctx, store.VMSchedule{
		HostID: "host-1", VMName: "test1", Kind: "power", IntervalHours: 24,
		RetainCount: 1, PowerAction: "start", Enabled: true, NextRunAt: again,
	}); err != nil {
		t.Fatal(err)
	}
	w.runner = shutoff
	w.enqueueDueVMSchedules(ctx)
	jobs, err = db.ListJobs(ctx, "system:schedule", true, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 1 || !strings.Contains(jobs[0].Label, "定时电源") {
		t.Fatalf("shut off start jobs = %#v", jobs)
	}
}

func newScheduleTestStore(t *testing.T) *store.Store {
	t.Helper()
	baseURL := os.Getenv("WVC_TEST_DATABASE_URL")
	if baseURL == "" {
		t.Skip("WVC_TEST_DATABASE_URL is not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	schema := "wvc_sched_" + randomScheduleHex(t)
	admin, err := pgx.Connect(ctx, baseURL)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, `CREATE SCHEMA `+schema); err != nil {
		_ = admin.Close(ctx)
		t.Fatal(err)
	}
	_ = admin.Close(ctx)
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()
		conn, err := pgx.Connect(cleanupCtx, baseURL)
		if err != nil {
			t.Log(err)
			return
		}
		defer conn.Close(cleanupCtx)
		_, _ = conn.Exec(cleanupCtx, `DROP SCHEMA IF EXISTS `+schema+` CASCADE`)
	})
	parsed, err := url.Parse(baseURL)
	if err != nil {
		t.Fatal(err)
	}
	query := parsed.Query()
	query.Set("options", "-csearch_path="+schema)
	parsed.RawQuery = query.Encode()
	opened, err := store.Open(ctx, parsed.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(opened.Close)
	if err := opened.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	return opened
}

func randomScheduleHex(t *testing.T) string {
	t.Helper()
	buf := make([]byte, 4)
	if _, err := rand.Read(buf); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(buf)
}

func TestNextScheduleRunKeepsTimezoneAndDoesNotSkip(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 27, 10, 30, 0, 0, loc)
	item := store.VMSchedule{IntervalHours: 24, NextRunAt: time.Date(2026, 12, 25, 9, 0, 0, 0, loc)}
	next := nextScheduleRun(item, now)
	if !next.After(now) || next.Location() != loc || next.Hour() != 9 {
		t.Fatalf("next = %s", next)
	}
	if next.Sub(now) > 24*time.Hour {
		t.Fatalf("next skipped more than one interval: %s", next)
	}
	again := nextScheduleRun(store.VMSchedule{IntervalHours: 24, NextRunAt: next}, next.Add(time.Second))
	if !again.After(next) || again.Sub(next) != 24*time.Hour {
		t.Fatalf("second tick = %s", again)
	}
}

func TestBackupGuestActiveSkipsShutoff(t *testing.T) {
	ready, known := backupGuestActive("shut off", true)
	if ready || !known {
		t.Fatalf("shut off = ready %v known %v", ready, known)
	}
	ready, known = backupGuestActive("关闭", true)
	if ready || !known {
		t.Fatalf("chinese shut off before canonical map = ready %v known %v", ready, known)
	}
	for _, state := range []string{"running", "paused", "运行", "已暂停"} {
		canonical := state
		if state == "运行" || state == "已暂停" {
			canonical = libvirt.CanonicalDomainInfo(map[string]string{"State": state})["State"]
		}
		ready, known = backupGuestActive(canonical, true)
		if !ready || !known {
			t.Fatalf("%s = ready %v known %v", state, ready, known)
		}
	}
	if ready, known = backupGuestActive("", false); ready || known {
		t.Fatalf("unread state = ready %v known %v", ready, known)
	}
}

func TestNextBackupRunKeepsTimezoneAndDoesNotSkip(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 27, 10, 30, 0, 0, loc)
	policy := store.BackupPolicy{IntervalHours: 24, NextRunAt: time.Date(2026, 12, 25, 9, 0, 0, 0, loc)}
	next := nextBackupRun(policy, now)
	if !next.After(now) || next.Location() != loc || next.Hour() != 9 || next.Day() != 28 {
		t.Fatalf("next = %s", next)
	}
	if next.Sub(now) > 24*time.Hour {
		t.Fatalf("next skipped more than one interval: %s", next)
	}
	again := nextBackupRun(store.BackupPolicy{IntervalHours: 24, NextRunAt: next}, next.Add(time.Second))
	if !again.After(next) || again.Sub(next) != 24*time.Hour {
		t.Fatalf("second tick = %s", again)
	}
}

func TestSnapshotPruneKeepsNewestAutomaticOnly(t *testing.T) {
	items := []checkpointNode{
		{Name: "auto-20261225-010000", Created: "2026-12-25 09:00", Parent: ""},
		{Name: "before upgrade", Created: "2026-12-26 09:00", Parent: "auto-20261225-010000"},
		{Name: "auto-20261227-010000", Created: "2026-12-27 09:00", Parent: "before upgrade"},
		{Name: "auto-20261228-010000", Created: "2026-12-28 09:00", Parent: "auto-20261227-010000"},
	}
	got := snapshotNamesToPrune(items, 2)
	if join(got) != "auto-20261225-010000" {
		t.Fatalf("prune = %#v, want only the oldest automatic snapshot", got)
	}
	if snapshotNamesToPrune(items, 0) != nil || snapshotNamesToPrune(items, 3) != nil {
		t.Fatal("invalid or sufficient retain pruned snapshots")
	}
}

func TestSnapshotPruneDeletesChildBeforeParent(t *testing.T) {
	items := []checkpointNode{
		{Name: "auto-20261225-010000", Created: "2026-12-25 09:00"},
		{Name: "auto-20261226-010000", Created: "2026-12-26 09:00", Parent: "auto-20261225-010000"},
		{Name: "auto-20261227-010000", Created: "2026-12-27 09:00", Parent: "auto-20261226-010000"},
	}
	got := snapshotNamesToPrune(items, 1)
	if join(got) != "auto-20261226-010000 auto-20261225-010000" {
		t.Fatalf("prune = %#v, want child before parent", got)
	}
}

func TestSnapshotPruneRejectsNamesOutsideTheSchedule(t *testing.T) {
	for _, name := range []string{"--metadata", "../snap", "auto-20261225-010000-extra", "manual"} {
		args := []string{"snapshot-delete", "web", name}
		if _, err := command.JobMinimumRole("vm-action", "virsh", args); err == nil && (name == "--metadata" || name == "../snap") {
			t.Fatalf("snapshot prune accepted %q", name)
		}
		if scheduledSnapshotName(name) {
			t.Fatalf("manual or malformed name counted as automatic: %q", name)
		}
	}
	if !scheduledSnapshotName("auto-20261225-010000") {
		t.Fatal("scheduled snapshot name was rejected")
	}
}

func TestSnapshotsFromParentTable(t *testing.T) {
	rows := [][]string{{"auto-20261225-010000", "2026-12-25 09:00", "running", "before upgrade"}}
	got := snapshotsFromTable(rows)
	if len(got) != 1 || got[0].Name != "auto-20261225-010000" || got[0].Created != "2026-12-25 09:00" || got[0].Parent != "before upgrade" {
		t.Fatalf("parsed = %#v", got)
	}
	root := snapshotsFromTable([][]string{{"auto-20261225-010000", "2026-12-25 09:00", "shutoff", "-"}})
	if len(root) != 1 || root[0].Parent != "" {
		t.Fatalf("root = %#v", root)
	}
}

func TestManualCheckpointDoesNotStartRetention(t *testing.T) {
	script := filepath.Join(t.TempDir(), "virsh")
	body := `#!/bin/sh
printf '%s\n' "$@" >> "$VIRSH_LOG"
if [ "$1" = checkpoint-list ]; then
  printf '%s\n' " Name                 Creation Time          Parent" "-----------------------------------------------" " auto-20261225-010000 2026-12-25 09:00:00 -"
  exit 0
fi
if [ "$1" = checkpoint-delete ]; then
  echo "deleted $3" >&2
  exit 0
fi
exit 0
`
	if err := os.WriteFile(script, []byte(body), 0o700); err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(t.TempDir(), "virsh.log")
	t.Setenv("VIRSH_LOG", logPath)
	runner := command.NewRunner(config.Config{
		VirshBin: script, QemuImgBin: "missing-qemu-img", QemuIOBin: "missing-qemu-io",
		QemuNbdBin: "missing-qemu-nbd", SSHBin: "missing-ssh", RemotePATH: "/usr/bin:/bin",
		MaxOutputBytes: 4096, MaxArgs: 32, MaxStdinBytes: 1024,
		CommandTimeout: 5 * time.Second, MaxTimeout: time.Minute,
	})
	worker := &Worker{runner: runner, log: slog.New(slog.DiscardHandler)}
	target, err := command.ResolveTarget("qemu:///session")
	if err != nil {
		t.Fatal(err)
	}
	manual := &store.Job{
		ID: "job-manual", UserID: "user-1", Kind: "backup-policy",
		ArgsJSON:  `["checkpoint-create-as","web","--name","auto-20261228-010000"]`,
		DedupeKey: "manual",
	}
	if note := worker.pruneScheduledCheckpoints(context.Background(), manual, target); note != "" {
		t.Fatalf("manual checkpoint started retention: %q", note)
	}
	scheduledName := &store.Job{
		ID: "job-named", UserID: "system:backup", Kind: "backup-policy",
		ArgsJSON:  `["checkpoint-create-as","web","--name","nightly"]`,
		DedupeKey: "backup:policy-1:2026-12-28T01:00:00Z",
	}
	if note := worker.pruneScheduledCheckpoints(context.Background(), scheduledName, target); note != "" {
		t.Fatalf("non-automatic checkpoint name started retention: %q", note)
	}
	logged, err := os.ReadFile(logPath)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if strings.Contains(string(logged), "checkpoint-") {
		t.Fatalf("manual checkpoint talked to virsh: %s", logged)
	}
}

func TestManualSnapshotDoesNotStartRetention(t *testing.T) {
	script := filepath.Join(t.TempDir(), "virsh")
	body := `#!/bin/sh
printf '%s\n' "$@" >> "$VIRSH_LOG"
if [ "$1" = snapshot-list ]; then
  printf '%s\n' " Name                 Creation Time          State     Parent" "----------------------------------------------------------" " auto-20261225-010000 2026-12-25 09:00:00 running  -"
  exit 0
fi
if [ "$1" = snapshot-delete ]; then
  echo "deleted $3" >&2
  exit 0
fi
exit 0
`
	if err := os.WriteFile(script, []byte(body), 0o700); err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(t.TempDir(), "virsh.log")
	t.Setenv("VIRSH_LOG", logPath)
	runner := command.NewRunner(config.Config{
		VirshBin: script, QemuImgBin: "missing-qemu-img", QemuIOBin: "missing-qemu-io",
		QemuNbdBin: "missing-qemu-nbd", SSHBin: "missing-ssh", RemotePATH: "/usr/bin:/bin",
		MaxOutputBytes: 4096, MaxArgs: 32, MaxStdinBytes: 1024,
		CommandTimeout: 5 * time.Second, MaxTimeout: time.Minute,
	})
	worker := &Worker{runner: runner, log: slog.New(slog.DiscardHandler)}
	target, err := command.ResolveTarget("qemu:///session")
	if err != nil {
		t.Fatal(err)
	}
	manual := &store.Job{
		ID: "job-manual", UserID: "user-1", Kind: "vm-action",
		ArgsJSON:  `["snapshot-create-as","web","auto-20261228-010000"]`,
		DedupeKey: "manual",
	}
	if note := worker.pruneScheduledSnapshots(context.Background(), manual, target); note != "" {
		t.Fatalf("manual snapshot started retention: %q", note)
	}
	logged, err := os.ReadFile(logPath)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if strings.Contains(string(logged), "snapshot-") {
		t.Fatalf("manual snapshot talked to virsh: %s", logged)
	}
}

func TestScheduledSnapshotVM(t *testing.T) {
	if scheduledSnapshotVM(`["snapshot-create-as","web","auto-20261225-010000"]`) != "web" {
		t.Fatal("vm name missing")
	}
	for _, raw := range []string{`["shutdown","web"]`, `[]`, `not-json`} {
		if scheduledSnapshotVM(raw) != "" {
			t.Fatalf("non-snapshot job parsed a vm from %s", raw)
		}
	}
}
