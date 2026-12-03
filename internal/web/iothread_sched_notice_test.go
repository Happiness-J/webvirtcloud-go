package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingIOThreadSched(t *testing.T) {
	if !missingIOThreadSched(`<domain><cputune><vcpusched vcpus="0" scheduler="fifo" priority="1"/></cputune></domain>`) {
		t.Fatal("vcpusched without iothreadsched was not marked")
	}
	if !missingIOThreadSched(`<domain><cputune><emulatorsched scheduler="fifo" priority="1"/></cputune></domain>`) {
		t.Fatal("emulatorsched without iothreadsched was not marked")
	}
	if !missingIOThreadSched(`<domain><cputune><iothread_period>100000</iothread_period><iothread_quota>50000</iothread_quota></cputune></domain>`) {
		t.Fatal("iothread period without iothreadsched was not marked")
	}
	if !missingIOThreadSched(`<domain><cputune><vcpusched vcpus="0-1" scheduler="rr"/><emulatorsched scheduler="fifo"/><iothread_period>100000</iothread_period><iothread_quota>-1</iothread_quota></cputune></domain>`) {
		t.Fatal("vCPU policy, emulator policy, and iothread period without iothreadsched were not marked")
	}
	if !missingIOThreadSched(`<domain><cputune><iothreadsched/></cputune></domain>`) {
		t.Fatal("iothreadsched without iothreads and scheduler was not marked")
	}
	if !missingIOThreadSched(`<domain><cputune><iothreadsched iothreads="1"/></cputune></domain>`) {
		t.Fatal("iothreadsched without scheduler was not marked")
	}
	if !missingIOThreadSched(`<domain><cputune><iothreadsched scheduler="fifo"/></cputune></domain>`) {
		t.Fatal("iothreadsched without iothreads was not marked")
	}
	if !missingIOThreadSched(`<domain><cputune><iothreadsched iothreads="  " scheduler="  "/></cputune></domain>`) {
		t.Fatal("blank iothreadsched attributes were not marked")
	}
	if missingIOThreadSched(`<domain><cputune><iothreadsched iothreads="1" scheduler="fifo" priority="1"/></cputune></domain>`) {
		t.Fatal("iothreadsched with iothreads and scheduler was marked")
	}
	if missingIOThreadSched(`<domain><cputune><vcpusched vcpus="0" scheduler="rr"/><emulatorsched scheduler="fifo"/><iothread_period>100000</iothread_period><iothread_quota>50000</iothread_quota><iothreadsched iothreads="1-2" scheduler="rr" priority="2"/></cputune></domain>`) {
		t.Fatal("iothreadsched beside vCPU policy, emulator policy, and iothread period was marked")
	}
	if missingIOThreadSched("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingIOThreadSched("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingIOThreadSched(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingIOThreadSched": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingiothreadsched", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 IO 线程调度策略", "cputune", "iothreadsched", "默认策略", "不改 CPU", "data-tip", "没有写明 vCPU 调度策略", "没有写明仿真线程调度策略", "没有写明 IO 线程调度周期"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingiothreadsched", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已写明 IO 线程调度策略") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
