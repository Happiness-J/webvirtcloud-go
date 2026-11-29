package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMemoryWithoutHeadroom(t *testing.T) {
	flat := `<domain><memory unit="KiB">4194304</memory><currentMemory unit="KiB">4194304</currentMemory></domain>`
	got := memoryWithoutHeadroom(flat)
	if got == nil || got.Current != "4194304" || got.Maximum != "4194304" {
		t.Fatalf("flat = %#v", got)
	}
	headroom := `<domain><memory unit="KiB">8388608</memory><currentMemory unit="KiB">4194304</currentMemory></domain>`
	if got := memoryWithoutHeadroom(headroom); got != nil {
		t.Fatalf("headroom = %#v", got)
	}
	onlyMax := `<domain><memory unit="KiB">4194304</memory></domain>`
	if got := memoryWithoutHeadroom(onlyMax); got != nil {
		t.Fatalf("maximum only = %#v", got)
	}
}

func TestMemoryWithoutHeadroomRejectsBrokenXML(t *testing.T) {
	if got := memoryWithoutHeadroom("<domain>"); got != nil {
		t.Fatalf("broken xml = %#v", got)
	}
	if got := memoryWithoutHeadroom("  "); got != nil {
		t.Fatalf("blank xml = %#v", got)
	}
}

func TestVMDetailRendersFlatMemoryLimit(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"FlatMemory": &flatMemoryLimit{Current: "4194304", Maximum: "4194304"},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "flatmemory", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"内存没有设置上限", "4194304", "不能在不关机的情况下再往上加", "不改内存"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
}
