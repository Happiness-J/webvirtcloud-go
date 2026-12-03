package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingEnergyTune(t *testing.T) {
	if !missingEnergyTune(`<domain><cputune><cachetune vcpus="0-1"><cache id="0" level="3" type="both" size="1" unit="MiB"/></cachetune></cputune></domain>`) {
		t.Fatal("cachetune without energytune was not marked")
	}
	if !missingEnergyTune(`<domain><cputune><memorytune vcpus="0-3"><node id="0" bandwidth="60"/></memorytune></cputune></domain>`) {
		t.Fatal("memorytune without energytune was not marked")
	}
	if !missingEnergyTune(`<domain><cputune><cachetune vcpus="0"><cache id="0" level="3"/></cachetune><memorytune vcpus="0"><node id="0" bandwidth="60"/></memorytune></cputune></domain>`) {
		t.Fatal("cachetune and memorytune without energytune were not marked")
	}
	if !missingEnergyTune(`<domain><cputune><energytune/></cputune></domain>`) {
		t.Fatal("energytune without vcpus was not marked")
	}
	if !missingEnergyTune(`<domain><cputune><energytune vcpus="  "><rapl id="0"/></energytune></cputune></domain>`) {
		t.Fatal("blank energytune vcpus was not marked")
	}
	if !missingEnergyTune(`<domain><cputune><energytune vcpus="0-3"/></cputune></domain>`) {
		t.Fatal("energytune without rapl was not marked")
	}
	if !missingEnergyTune(`<domain><cputune><energytune vcpus="0"><rapl/></energytune></cputune></domain>`) {
		t.Fatal("energytune rapl without id was not marked")
	}
	if missingEnergyTune(`<domain><cputune><energytune vcpus="0-3"><rapl id="0"/></energytune></cputune></domain>`) {
		t.Fatal("energytune with rapl package was marked")
	}
	if missingEnergyTune(`<domain><cputune><cachetune vcpus="0"><cache id="0" level="3"/></cachetune><memorytune vcpus="0"><node id="0" bandwidth="60"/></memorytune><energytune vcpus="0-3"><rapl id="0"/></energytune></cputune></domain>`) {
		t.Fatal("energytune beside cachetune and memorytune was marked")
	}
	if missingEnergyTune("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingEnergyTune("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingEnergyTune(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingEnergyTune": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingenergytune", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 CPU 能耗监测", "cputune", "energytune", "监测分组", "不改 CPU", "data-tip", "没有写明 CPU 缓存分配", "没有写明内存带宽分配"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingenergytune", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机没有填写") {
		t.Fatal("empty data rendered the missing notice")
	}
}
