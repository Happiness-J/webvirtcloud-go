package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

const multiNodeCaps = `<capabilities><host><topology><cells num="2"><cell id="0"><cpus num="2"><cpu id="0"/><cpu id="1"/></cpus></cell><cell id="1"><cpus num="2"><cpu id="2"/><cpu id="3"/></cpus></cell></cells></topology></host></capabilities>`
const singleNodeCaps = `<capabilities><host><topology><cells num="1"><cell id="0"><cpus num="4"><cpu id="0"/><cpu id="1"/><cpu id="2"/><cpu id="3"/></cpus></cell></cells></topology></host></capabilities>`

func TestUnboundNUMAKeepsOnlyRunningGuestsOnMultiNodeHosts(t *testing.T) {
	plain := `<domain type="kvm"><name>web</name></domain>`
	bound := `<domain type="kvm"><name>web</name><numatune><memory mode="strict" nodeset="0"/></numatune></domain>`
	memnode := `<domain type="kvm"><numatune><memnode cellid="0" mode="strict" nodeset="1"/></numatune></domain>`
	if unboundNUMA("shutoff", plain, multiNodeCaps) {
		t.Fatal("a shut-off VM was marked")
	}
	if unboundNUMA("running", plain, singleNodeCaps) {
		t.Fatal("a single-node host was marked")
	}
	if unboundNUMA("running", bound, multiNodeCaps) {
		t.Fatal("a nodeset binding was marked")
	}
	if unboundNUMA("running", memnode, multiNodeCaps) {
		t.Fatal("a memnode binding was marked")
	}
	if unboundNUMA("running", "", multiNodeCaps) || unboundNUMA("running", plain, "") {
		t.Fatal("an unreadable definition or topology was marked")
	}
	if unboundNUMA("running", "<not", multiNodeCaps) {
		t.Fatal("invalid domain XML was marked")
	}
	if !unboundNUMA("running", plain, multiNodeCaps) {
		t.Fatal("a running unbound VM on a multi-node host was not marked")
	}
}

func TestVMListRendersUnboundNUMA(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vms", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Groups":   []vmGroup{{Host: store.Host{ID: "host", Name: "compute"}, Domains: []libvirt.Domain{{Name: "web", State: "running", Autostart: "enable"}}}},
		"Unbacked": map[string]bool{}, "NoAgent": map[string]bool{}, "NoAddress": map[string]bool{}, "NoCurrent": map[string]bool{}, "BootMenu": map[string]bool{}, "EmptyCDROM": map[string]bool{}, "NoMemory": map[string]bool{}, "NoWatchdog": map[string]bool{}, "Exposed": map[string]bool{},
		"NoNUMA": map[string]bool{"host/web": true},
	}}
	var rendered strings.Builder
	if err := templates["vms"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	if strings.Count(body, "没有 NUMA 绑定") < 2 || !strings.Contains(body, "也不绑定，也不迁移") {
		t.Fatal("marker missing")
	}
}

func TestVMDetailRendersUnboundNUMA(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "web", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Host": store.Host{ID: "host", Name: "compute"}, "VM": "web", "NoNUMA": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "nonuma", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	if !strings.Contains(body, "没有绑到 NUMA 节点") || !strings.Contains(body, "不绑定，也不迁移") {
		t.Fatal(body)
	}
}
