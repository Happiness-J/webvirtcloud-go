package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestSerialsWithoutTargetPort(t *testing.T) {
	if serialsWithoutTargetPort(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a serial device was marked")
	}
	if serialsWithoutTargetPort(`<domain><devices><serial type="pty"></serial></devices></domain>`) {
		t.Fatal("omitted port was marked")
	}
	if serialsWithoutTargetPort(`<domain><devices><serial type="pty"><target type="isa-serial" port="0"></target></serial></devices></domain>`) {
		t.Fatal("port zero was marked")
	}
	if !serialsWithoutTargetPort(`<domain><devices><serial type="file"><target type="isa-serial" port="  "></target></serial></devices></domain>`) {
		t.Fatal("blank port was not marked")
	}
	if !serialsWithoutTargetPort(`<domain><devices><serial type="tcp"><target port=""></target></serial></devices></domain>`) {
		t.Fatal("empty port was not marked")
	}
	if !serialsWithoutTargetPort(`<domain><devices><serial type="unix"><target port="other"></target></serial></devices></domain>`) {
		t.Fatal("non-numeric port was not marked")
	}
	if !serialsWithoutTargetPort(`<domain><devices><serial type="pty"><target port="-1"></target></serial></devices></domain>`) {
		t.Fatal("negative port was not marked")
	}
	if serialsWithoutTargetPort(`<domain><devices><serial type="pty"><target port="0"></target></serial><serial type="file"><target port="1"></target></serial></devices></domain>`) {
		t.Fatal("known ports were marked")
	}
	if !serialsWithoutTargetPort(`<domain><devices><serial type="pty"><target port="0"></target></serial><serial type="file"><target port=" "></target></serial></devices></domain>`) {
		t.Fatal("one blank port among known ports was not marked")
	}
	if serialsWithoutTargetPort(`<domain><devices><serial><target port="1"></target></serial></devices></domain>`) {
		t.Fatal("known port without a type was marked")
	}
	if serialsWithoutTargetPort("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if serialsWithoutTargetPort("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingSerialTargetPort(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingSerialTargetPort": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingserialtargetport", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明串口目标端口", "port", "不改串口", "data-tip", "没有写明串口目标类型", "省略"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingserialtargetport", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有串口，但 target port") {
		t.Fatal("empty data rendered the missing notice")
	}
}
