package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestBalloonsWithoutAddress(t *testing.T) {
	if balloonsWithoutAddress(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory balloon was marked")
	}
	missing := balloonsWithoutAddress(`<domain><devices><memballoon model="virtio"></memballoon></devices></domain>`)
	if len(missing) != 1 || missing[0].Model != "virtio" {
		t.Fatal("balloon without an address type was not marked")
	}
	blank := balloonsWithoutAddress(`<domain><devices><memballoon model="none"><address type="  "></address></memballoon></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "none" {
		t.Fatal("blank address type was not marked")
	}
	unnamed := balloonsWithoutAddress(`<domain><devices><memballoon></memballoon></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatal("balloon without a model or address was not marked")
	}
	if balloonsWithoutAddress(`<domain><devices><memballoon model="virtio"><address type="pci"></address></memballoon></devices></domain>`) != nil {
		t.Fatal("balloon with an address type was marked")
	}
	mixed := balloonsWithoutAddress(`<domain><devices><memballoon model="virtio"><address type="pci"></address></memballoon><memballoon model="xen"></memballoon></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "xen" {
		t.Fatal("one unset address among addressed balloons was not marked")
	}
	if balloonsWithoutAddress(`<domain><devices><memory model="dimm"></memory></devices></domain>`) != nil {
		t.Fatal("memory device was marked as a balloon")
	}
	if balloonsWithoutAddress("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if balloonsWithoutAddress("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingBalloonAddress(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingBalloonAddresses": []missingBalloonAddress{{Model: "virtio"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingballoonaddress", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存气球地址", "address type", "不改气球", "data-tip", "没有写明内存气球型号", "virtio", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingballoonaddress", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些内存气球没有填写 address type") {
		t.Fatal("empty data rendered the missing notice")
	}
}
