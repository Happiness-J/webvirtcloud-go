package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestConsolesWithoutTargetPort(t *testing.T) {
	if consolesWithoutTargetPort(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a console was marked")
	}
	if consolesWithoutTargetPort(`<domain><devices><console type="pty"></console></devices></domain>`) {
		t.Fatal("omitted port was marked")
	}
	if consolesWithoutTargetPort(`<domain><devices><console type="pty"><target type="serial" port="0"></target></console></devices></domain>`) {
		t.Fatal("port zero was marked")
	}
	if !consolesWithoutTargetPort(`<domain><devices><console type="pty"><target type="virtio" port="  "></target></console></devices></domain>`) {
		t.Fatal("blank port was not marked")
	}
	if !consolesWithoutTargetPort(`<domain><devices><console type="pty"><target port=""></target></console></devices></domain>`) {
		t.Fatal("empty port was not marked")
	}
	if !consolesWithoutTargetPort(`<domain><devices><console type="pty"><target port="other"></target></console></devices></domain>`) {
		t.Fatal("non-numeric port was not marked")
	}
	if !consolesWithoutTargetPort(`<domain><devices><console type="pty"><target port="-1"></target></console></devices></domain>`) {
		t.Fatal("negative port was not marked")
	}
	if consolesWithoutTargetPort(`<domain><devices><console type="pty"><target port="0"></target></console><console type="pty"><target port="1"></target></console></devices></domain>`) {
		t.Fatal("known ports were marked")
	}
	if !consolesWithoutTargetPort(`<domain><devices><console type="pty"><target port="0"></target></console><console type="pty"><target port=" "></target></console></devices></domain>`) {
		t.Fatal("one blank port among known ports was not marked")
	}
	if consolesWithoutTargetPort(`<domain><devices><console><target port="1"></target></console></devices></domain>`) {
		t.Fatal("known port without a type was marked")
	}
	if consolesWithoutTargetPort(`<domain><devices><graphics type="vnc" port=" "></graphics></devices></domain>`) {
		t.Fatal("graphics port was marked as a text console")
	}
	if consolesWithoutTargetPort("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if consolesWithoutTargetPort("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingConsoleTargetPort(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingConsoleTargetPort": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingconsoletargetport", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文本控制台目标端口", "port", "不改控制台", "data-tip", "没有写明文本控制台目标类型", "省略"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingconsoletargetport", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有文本控制台，但 target port") {
		t.Fatal("empty data rendered the missing notice")
	}
}
