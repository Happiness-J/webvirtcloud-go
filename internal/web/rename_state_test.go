package web

import (
	"os"
	"strings"
	"testing"
)

func TestRenameRequiresInactiveDomain(t *testing.T) {
	fileBytes, err := os.ReadFile("operations.go")
	if err != nil {
		t.Fatal(err)
	}
	file := string(fileBytes)
	start := strings.Index(file, "func (s *Server) vmRename")
	end := strings.Index(file[start:], "\nfunc ")
	if start < 0 || end < 0 {
		t.Fatal("vmRename not found")
	}
	body := file[start : start+end]
	stateCheck := strings.Index(body, `detail.Domain.State)) != "shut off"`)
	move := strings.Index(body, "RenameVMReferences")
	enqueue := strings.Index(body, "enqueueCommand")
	undo := strings.LastIndex(body, "RenameVMReferences")
	if stateCheck < 0 || move < 0 || enqueue < 0 || undo <= move {
		t.Fatalf("rename guards missing: state=%d move=%d enqueue=%d undo=%d", stateCheck, move, enqueue, undo)
	}
	if !(stateCheck < move && move < enqueue && enqueue < undo) {
		t.Fatal("rename changes platform rows before confirming the domain is shut off")
	}
	if !strings.Contains(body, "定时任务、权限和备份记录已改回原名称") {
		t.Fatal("failed enqueue does not tell the operator the rows were restored")
	}
}
