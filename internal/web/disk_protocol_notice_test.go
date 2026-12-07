package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutProtocol(t *testing.T) {
	if disksWithoutProtocol(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without disks was marked")
	}
	if disksWithoutProtocol(`<domain><devices><disk type="file" device="disk"><target dev="vda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("file disk was marked")
	}
	got := disksWithoutProtocol(`<domain><devices><disk type="network" device="disk"><source name="pool/vol"/><target dev="vda" bus="virtio"/></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "pool/vol" {
		t.Fatalf("network disk without protocol: %+v", got)
	}
	unknown := disksWithoutProtocol(`<domain><devices><disk type="network" device="disk"><source protocol="other" name="pool/vol"/><target dev="vdb"/></disk></devices></domain>`)
	if len(unknown) != 1 || unknown[0].Target != "vdb" {
		t.Fatalf("unknown protocol: %+v", unknown)
	}
	for _, protocol := range []string{"nbd", "rbd", "iscsi", "nfs"} {
		if disksWithoutProtocol(`<domain><devices><disk type="network" device="disk"><source protocol="`+protocol+`" name="pool/vol"/><target dev="vda" bus="virtio"/></disk></devices></domain>`) != nil {
			t.Fatalf("%s was marked", protocol)
		}
	}
	if disksWithoutProtocol(`<domain><devices><disk type="network" device="cdrom"><source name="pool/iso"/><target dev="sda"/></disk></devices></domain>`) != nil {
		t.Fatal("optical network device was marked")
	}
	if disksWithoutProtocol("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if disksWithoutProtocol("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskProtocol(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskProtocols": []missingDiskProtocol{{Target: "vda", Source: "pool/vol"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskprotocol", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网络磁盘协议", "protocol", "不改磁盘", "data-tip", "没有写明磁盘总线", "vda"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskprotocol", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些网络磁盘没有填写") {
		t.Fatal("empty data rendered the missing notice")
	}
}
