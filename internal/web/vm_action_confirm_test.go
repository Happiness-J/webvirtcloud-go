package web

import (
	"os"
	"strings"
	"testing"
)

func TestStartActionHasNoConfirmText(t *testing.T) {
	for _, action := range vmActions("admin", "shut off", "enable") {
		if action.Name == "start" && action.Confirm != "" {
			t.Fatalf("start confirm = %q", action.Confirm)
		}
	}
}

func TestActionTemplateSkipsEmptyConfirm(t *testing.T) {
	data, err := os.ReadFile("templates/vm_detail.html")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `{{if and (not .Destructive) .Confirm}}data-confirm=`) {
		t.Fatal("template renders confirmation attribute without text")
	}
}

func TestSnapshotRowDeleteConfirms(t *testing.T) {
	data, err := os.ReadFile("templates/vm_detail.html")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `虚拟机正在运行时不能恢复，请先关闭后再把磁盘切回快照时的文件。`) || !strings.Contains(string(data), `虚拟机正在运行时恢复会被拒绝，请先关闭。`) {
		t.Fatal("external snapshot revert still claims the panel shuts the VM down")
	}
	if !strings.Contains(string(data), `name="snapshot_kind"`) || !strings.Contains(string(data), `外部磁盘快照`) {
		t.Fatal("snapshot create form has no external disk snapshot choice")
	}
	if !strings.Contains(string(data), `{{if eq .Kind "external"}}确定删除外部磁盘快照 {{.Name}} 吗？有子快照，或父快照不是外部快照时会拒绝，不会级联删除。父快照也是外部快照时，这一层会合并回父磁盘，快照文件随后删除。已经切回更早的磁盘后，这一层删不掉。快照文件缺失时操作会失败。{{else}}确定删除快照 {{.Name}} 吗？有子快照时会拒绝，不会级联删除。没有子快照时只去掉这一层，删除后无法从这个名称恢复。{{end}}`) {
		t.Fatal("snapshot row delete has no type-specific confirmation")
	}
	if !strings.Contains(string(data), `data-confirm="确定删除检查点 {{.Name}} 吗？这个名称会消失，子检查点会改接到上一份检查点，磁盘位图仍留在子检查点上。删除后无法从这个名称复核备份链。"`) {
		t.Fatal("backup row delete has no confirmation")
	}
	if !strings.Contains(string(data), `name="target" placeholder="qemu+ssh://目标主机/system"`) || strings.Contains(string(data), `name="snapshot" placeholder="qemu+ssh://`) {
		t.Fatal("migrate form still labels the target as a snapshot")
	}
}
