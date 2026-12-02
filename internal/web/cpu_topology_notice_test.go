package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestCPUWithoutTopology(t *testing.T) {
	blank := cpuWithoutTopology(`<domain><cpu mode="host-passthrough"/></domain>`)
	if blank == nil {
		t.Fatal("cpu without topology was not marked")
	}
	if cpuWithoutTopology(`<domain><cpu mode="custom"><topology sockets="1" cores="2" threads="1"/></cpu></domain>`) != nil {
		t.Fatal("filled topology was marked")
	}
	if cpuWithoutTopology(`<domain><cpu><topology sockets="" cores="2" threads="1"/></cpu></domain>`) != nil {
		t.Fatal("topology element with a blank count was marked")
	}
	if cpuWithoutTopology(`<domain><vcpu>2</vcpu></domain>`) != nil {
		t.Fatal("guest without a cpu element was marked")
	}
	if cpuWithoutTopology("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if cpuWithoutTopology("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersCPUWithoutTopology(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"BlankCPUTopology": &blankCPUTopology{},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankcputopology", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"CPU 没有写明拓扑", "默认摊分", "不改 CPU", "data-tip", "NUMA"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankcputopology", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已填写拓扑") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
