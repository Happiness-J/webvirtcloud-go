package web

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestMonitoringChartScriptKeepsGapsAndLivePause(t *testing.T) {
	script, err := os.ReadFile("static/monitoring.js")
	if err != nil {
		t.Fatal(err)
	}
	premium, err := os.ReadFile("static/premium.js")
	if err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile("templates/monitoring.html")
	if err != nil {
		t.Fatal(err)
	}
	body := string(script) + string(premium) + string(page)
	for _, want := range []string{
		`data-range="5m"`, `data-range="15m"`, `data-range="1h"`, `data-range="6h"`, `data-range="24h"`,
		`id="monitor-live"`, `aria-pressed`, `visibilitychange`, `number-flow`,
		`monitor-charts`, `/static/monitoring-chart.js`, `searchParams.set("range"`,
		`刷新失败，仍显示上次数据。`, `监控数据暂时不可用`, `告警暂时不可用`, `class="monitor-failure"`, `className = "monitor-quiet"`, `所选范围没有虚拟机采样`, `采样 60 秒`,
		`dataset.state = "empty"`, `dataset.state = "alert"`, `dataset.state = "error"`, `data-state="empty"`,
		`numberSuffix`, `value.includes(".")`, `data-suffix="%"`,
		`el.closest(".monitor-kpi")`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("monitoring surface missing %s", want)
		}
	}
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node is not installed")
	}
	cmd := exec.Command("node", "--test", "static/monitoring-chart.test.js")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("chart script: %v\n%s", err, out)
	}
}
