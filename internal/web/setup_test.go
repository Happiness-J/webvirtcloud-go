package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/command"
)

func TestLocalCheckState(t *testing.T) {
	if checkState(true) != "可用" || checkState(false) != "未检测到" {
		t.Fatal(checkState(true))
	}
	if !setupNeeded(0) || setupNeeded(2) {
		t.Fatal("setup visibility")
	}
}

func TestSetupNetworkXML(t *testing.T) {
	xmlText, err := command.NetworkXML(command.NetworkDefinition{Name: "default", Mode: "nat", Address: "192.168.122.0", Prefix: 24})
	if err != nil || command.ValidateNetworkXML(xmlText) != nil {
		t.Fatal(err)
	}
}

func TestSetupExplainsOccupiedDefaultPool(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	var rendered strings.Builder
	if err := templates["setup"].ExecuteTemplate(&rendered, "content", pageData{Data: map[string]any{"Hosts": 1}}); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"不会重复创建", "默认存储目录已被其他存储池使用", "也不会创建 default", "页面会说明原因"} {
		if !strings.Contains(body, want) {
			t.Fatalf("setup hint missing %s: %s", want, body)
		}
	}
	if strings.Contains(body, "任务会记录失败而不覆盖") {
		t.Fatal("setup still says an occupied default pool fails as a task")
	}
}
