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
	if !strings.Contains(string(data), `data-confirm="确定删除快照 {{.Name}} 吗？删除后无法从这个名称恢复。"`) {
		t.Fatal("snapshot row delete has no confirmation")
	}
	if !strings.Contains(string(data), `data-confirm="确定删除检查点 {{.Name}} 吗？删除后无法从这个名称复核备份链。"`) {
		t.Fatal("backup row delete has no confirmation")
	}
}
