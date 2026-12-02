package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingEmulatorPeriod(t *testing.T) {
	if !missingEmulatorPeriod(`<domain><vcpu>2</vcpu></domain>`) {
		t.Fatal("domain without cputune was not marked")
	}
	if !missingEmulatorPeriod(`<domain><cputune><global_period>100000</global_period><global_quota>50000</global_quota><period>100000</period><quota>50000</quota></cputune></domain>`) {
		t.Fatal("global and vCPU period without emulator period was not marked")
	}
	if !missingEmulatorPeriod(`<domain><cputune><emulator_period>100000</emulator_period></cputune></domain>`) {
		t.Fatal("emulator_period without emulator_quota was not marked")
	}
	if !missingEmulatorPeriod(`<domain><cputune><emulator_quota>50000</emulator_quota></cputune></domain>`) {
		t.Fatal("emulator_quota without emulator_period was not marked")
	}
	if missingEmulatorPeriod(`<domain><cputune><emulator_period>100000</emulator_period><emulator_quota>50000</emulator_quota></cputune></domain>`) {
		t.Fatal("emulator_period and emulator_quota together were marked")
	}
	if missingEmulatorPeriod(`<domain><cputune><shares>2048</shares><period>100000</period><quota>50000</quota><global_period>100000</global_period><global_quota>-1</global_quota><emulator_period>100000</emulator_period><emulator_quota>-1</emulator_quota></cputune></domain>`) {
		t.Fatal("emulator period beside global and vCPU period was marked")
	}
	if missingEmulatorPeriod("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingEmulatorPeriod("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingEmulatorPeriod(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingEmulatorPeriod": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingemulatorperiod", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明仿真线程调度周期", "emulator_period", "emulator_quota", "默认周期", "不改 CPU", "data-tip", "CPU 没有写明全局调度周期", "CPU 没有写明调度周期"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingemulatorperiod", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已同时写明仿真线程调度周期") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
