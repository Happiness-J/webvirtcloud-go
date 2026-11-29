package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestSingleQueueVirtioNICs(t *testing.T) {
	xmlText := `<domain><devices>
		<interface type="network"><mac address="52:54:00:11:22:33"/><model type="virtio"/></interface>
		<interface type="bridge"><mac address="52:54:00:AA:BB:CC"/><model type="virtio"/><driver name="vhost" queues="1"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:04"/><model type="virtio"/><driver queues="4"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:01"/><model type="e1000e"/></interface>
		<interface type="user"><mac address="52:54:00:00:00:02"/></interface>
	</devices></domain>`
	got := singleQueueVirtioNICs(xmlText)
	if len(got) != 2 || got[0].MAC != "52:54:00:11:22:33" || got[0].Queues != 1 || got[1].MAC != "52:54:00:aa:bb:cc" || got[1].Queues != 1 {
		t.Fatalf("notices = %#v", got)
	}
}

func TestSingleQueueVirtioNICsRejectsBrokenXML(t *testing.T) {
	if got := singleQueueVirtioNICs("<domain>"); got != nil {
		t.Fatalf("broken xml = %#v", got)
	}
}

func TestVMDetailRendersSingleQueueNICs(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"SingleQueueNICs": []singleQueueNIC{{MAC: "52:54:00:11:22:33", Queues: 1}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "singlequeuenics", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"单队列 virtio", "52:54:00:11:22:33", "1 队列", "不改队列", "多 vCPU"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
}
