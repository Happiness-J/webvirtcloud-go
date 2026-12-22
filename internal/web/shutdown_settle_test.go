package web

import (
	"os"
	"strings"
	"testing"
)

func TestPowerSectionExplainsUnsettledShutdown(t *testing.T) {
	data, err := os.ReadFile("templates/vm_detail.html")
	if err != nil {
		t.Fatal(err)
	}
	body := string(data)
	for _, want := range []string{"任务成功表示域已经关机", "任务失败表示请求已发出但域仍在运行", "可以由运维人员强制断电", "保留磁盘", "同时删除关联磁盘"} {
		if !strings.Contains(body, want) {
			t.Fatalf("power section missing %q", want)
		}
	}
}
