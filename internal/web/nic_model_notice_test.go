package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithoutModel(t *testing.T) {
	if nicsWithoutModel(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a NIC was marked")
	}
	missing := nicsWithoutModel(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:01"></mac></interface></devices></domain>`)
	if len(missing) != 1 || missing[0].MAC != "52:54:00:00:00:01" {
		t.Fatal("NIC without a model was not marked")
	}
	blank := nicsWithoutModel(`<domain><devices><interface type="network"><model type="  "></model></interface></devices></domain>`)
	if len(blank) != 1 {
		t.Fatal("blank model was not marked")
	}
	unknown := nicsWithoutModel(`<domain><devices><interface type="user"><model type="other"></model></interface></devices></domain>`)
	if len(unknown) != 1 || unknown[0].MAC != "" {
		t.Fatal("unknown model was not marked")
	}
	for _, model := range []string{"virtio", "e1000e", "rtl8139", "vmxnet3", "virtio-transitional"} {
		if nicsWithoutModel(`<domain><devices><interface type="bridge"><model type="`+model+`"></model></interface></devices></domain>`) != nil {
			t.Fatalf("%s was marked", model)
		}
	}
	mixed := nicsWithoutModel(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:02"></mac><model type="virtio"></model></interface><interface type="network"><mac address="52:54:00:00:00:03"></mac></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].MAC != "52:54:00:00:00:03" {
		t.Fatal("one unset model among known models was not marked")
	}
	if nicsWithoutModel(`<domain><devices><interface><model type="virtio"></model></interface></devices></domain>`) != nil {
		t.Fatal("known model without a connection type was marked")
	}
	if nicsWithoutModel("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if nicsWithoutModel("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingNICModel(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingNICModel": []missingNICModel{{MAC: "52:54:00:00:00:09"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnicmodel", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡型号", "model", "virtio", "e1000e", "不改网卡", "data-tip", "没有写明网卡连接类型", "52:54:00:00:00:09"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnicmodel", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些网卡没有把 model") {
		t.Fatal("empty data rendered the missing notice")
	}
}
