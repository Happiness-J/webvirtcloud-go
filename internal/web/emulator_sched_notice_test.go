package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingEmulatorSched(t *testing.T) {
	if !missingEmulatorSched(`<domain><cputune><vcpusched vcpus="0" scheduler="fifo" priority="1"/></cputune></domain>`) {
		t.Fatal("vcpusched without emulatorsched was not marked")
	}
	if !missingEmulatorSched(`<domain><cputune><emulator_period>100000</emulator_period><emulator_quota>50000</emulator_quota></cputune></domain>`) {
		t.Fatal("emulator period without emulatorsched was not marked")
	}
	if !missingEmulatorSched(`<domain><cputune><vcpusched vcpus="0-1" scheduler="rr"/><emulator_period>100000</emulator_period><emulator_quota>-1</emulator_quota></cputune></domain>`) {
		t.Fatal("vCPU policy and emulator period without emulatorsched were not marked")
	}
	if !missingEmulatorSched(`<domain><cputune><emulatorsched/></cputune></domain>`) {
		t.Fatal("emulatorsched without scheduler was not marked")
	}
	if !missingEmulatorSched(`<domain><cputune><emulatorsched scheduler="  "/></cputune></domain>`) {
		t.Fatal("blank emulatorsched scheduler was not marked")
	}
	if missingEmulatorSched(`<domain><cputune><emulatorsched scheduler="fifo" priority="1"/></cputune></domain>`) {
		t.Fatal("emulatorsched with scheduler was marked")
	}
	if missingEmulatorSched(`<domain><cputune><vcpusched vcpus="0" scheduler="rr"/><emulator_period>100000</emulator_period><emulator_quota>50000</emulator_quota><emulatorsched scheduler="fifo" priority="2"/></cputune></domain>`) {
		t.Fatal("emulatorsched beside vCPU policy and emulator period was marked")
	}
	if missingEmulatorSched("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingEmulatorSched("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingEmulatorSched(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingEmulatorSched": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingemulatorsched", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明仿真线程调度策略", "cputune", "emulatorsched", "默认策略", "不改 CPU", "data-tip", "没有写明 vCPU 调度策略", "没有写明仿真线程调度周期"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingemulatorsched", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已写明仿真线程调度策略") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
