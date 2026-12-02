package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingVCPUSched(t *testing.T) {
	if !missingVCPUSched(`<domain><cputune><shares>1024</shares></cputune></domain>`) {
		t.Fatal("shares without vcpusched were not marked")
	}
	if !missingVCPUSched(`<domain><cputune><period>100000</period><quota>50000</quota></cputune></domain>`) {
		t.Fatal("period and quota without vcpusched were not marked")
	}
	if !missingVCPUSched(`<domain><cputune><shares>2048</shares><period>100000</period><quota>50000</quota></cputune></domain>`) {
		t.Fatal("shares plus period and quota without vcpusched were not marked")
	}
	if !missingVCPUSched(`<domain><cputune><vcpusched/></cputune></domain>`) {
		t.Fatal("vcpusched without vcpus and scheduler was not marked")
	}
	if !missingVCPUSched(`<domain><cputune><vcpusched vcpus="0"/></cputune></domain>`) {
		t.Fatal("vcpusched without scheduler was not marked")
	}
	if !missingVCPUSched(`<domain><cputune><vcpusched scheduler="fifo"/></cputune></domain>`) {
		t.Fatal("vcpusched without vcpus was not marked")
	}
	if !missingVCPUSched(`<domain><cputune><vcpusched vcpus="  " scheduler="  "/></cputune></domain>`) {
		t.Fatal("blank vcpusched attributes were not marked")
	}
	if missingVCPUSched(`<domain><cputune><vcpusched vcpus="0" scheduler="fifo" priority="1"/></cputune></domain>`) {
		t.Fatal("vcpusched with vcpus and scheduler was marked")
	}
	if missingVCPUSched(`<domain><cputune><shares>2048</shares><period>100000</period><quota>50000</quota><vcpusched vcpus="0-1" scheduler="rr" priority="2"/></cputune></domain>`) {
		t.Fatal("vcpusched beside shares, period, and quota was marked")
	}
	if missingVCPUSched("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingVCPUSched("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingVCPUSched(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingVCPUSched": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvcpusched", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 vCPU 调度策略", "cputune", "vcpusched", "默认策略", "不改 CPU", "data-tip", "CPU 没有写明调度份额", "CPU 没有写明调度周期"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvcpusched", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已写明 vCPU 调度策略") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
