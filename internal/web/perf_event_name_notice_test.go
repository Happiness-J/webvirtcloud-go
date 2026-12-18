package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidPerfEventName(t *testing.T) {
	if invalidPerfEventName(`<domain><perf><event name="cmt" enabled="yes"/></perf></domain>`) {
		t.Fatal("cmt")
	}
	if invalidPerfEventName(`<domain><perf><event name=" CPU_CYCLES " enabled="no"/></perf></domain>`) {
		t.Fatal("trimmed cycles")
	}
	for _, name := range []string{"mbmt", "mbml", "instructions", "cache_references", "cache_misses", "branch_instructions", "branch_misses", "bus_cycles", "stalled_cycles_frontend", "stalled_cycles_backend", "ref_cpu_cycles", "cpu_clock", "task_clock", "page_faults", "context_switches", "cpu_migrations", "page_faults_min", "page_faults_maj", "alignment_faults", "emulation_faults"} {
		if invalidPerfEventName(`<domain><perf><event name="` + name + `"/></perf></domain>`) {
			t.Fatal(name)
		}
	}
	if invalidPerfEventName(`<domain><perf><event enabled="yes"/></perf></domain>`) {
		t.Fatal("omitted name")
	}
	if invalidPerfEventName(`<domain><perf><event name="cmt"><foo name=""/></event></perf></domain>`) {
		t.Fatal("nested name")
	}
	if invalidPerfEventName(`<domain></domain>`) {
		t.Fatal("omitted perf")
	}
	if invalidPerfEventName(`<domain><perf></perf></domain>`) {
		t.Fatal("omitted event")
	}
	if invalidPerfEventName(`<domain><perf><event enabled="maybe"/></perf></domain>`) {
		t.Fatal("enabled is not a name")
	}
	if invalidPerfEventName(`<domain><keywrap><cipher state="maybe"/></keywrap></domain>`) {
		t.Fatal("cipher state is not an event name")
	}
	if !invalidPerfEventName(`<domain><perf><event name=""/></perf></domain>`) {
		t.Fatal("empty name")
	}
	if !invalidPerfEventName(`<domain><perf><event name="  "/></perf></domain>`) {
		t.Fatal("blank name")
	}
	if !invalidPerfEventName(`<domain><perf><event name="cycles"/></perf></domain>`) {
		t.Fatal("unknown name")
	}
	if !invalidPerfEventName(`<domain><perf><event name="cmt mbmt"/></perf></domain>`) {
		t.Fatal("combined name")
	}
	if !invalidPerfEventName(`<domain><perf><event name="on"/></perf></domain>`) {
		t.Fatal("state value is not an event name")
	}
	if invalidPerfEventName(`<perf><event name=""/></perf><domain><perf><event name="cmt"/></perf></domain>`) {
		t.Fatal("perf outside domain")
	}
	if invalidPerfEventName(`<domain><devices><perf><event name=""/></perf></devices></domain>`) {
		t.Fatal("perf not a direct child")
	}
	if invalidPerfEventName("<not") {
		t.Fatal("unreadable xml")
	}
	if invalidPerfEventName("  ") {
		t.Fatal("blank xml")
	}
}

func TestVMDetailRendersInvalidPerfEventName(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidPerfEventName": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidperfeventname", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明性能事件", "event", "不显示事件名", "不改性能统计", "data-tip", "没有写明密钥封装状态"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, `name="`) {
		t.Fatal("notice showed an event name as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidperfeventname", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 name") && strings.Contains(rendered.String(), "但仍没有可用事件") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有 event 元素、没有 name 属性，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
