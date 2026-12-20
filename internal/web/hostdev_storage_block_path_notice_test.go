package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidStorageBlockPath(t *testing.T) {
	blank := hostdevsWithInvalidStorageBlockPath(`<domain><devices><hostdev type="storage"><source><block></block></source></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "storage" {
		t.Fatalf("blank block = %+v", blank)
	}
	spaces := hostdevsWithInvalidStorageBlockPath(`<domain><devices><hostdev type=" STORAGE "><source><block>   </block></source></hostdev></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "STORAGE" {
		t.Fatalf("spaces = %+v", spaces)
	}
	relative := hostdevsWithInvalidStorageBlockPath(`<domain><devices><hostdev type="storage"><source><block>dev/disk</block></source></hostdev></devices></domain>`)
	if len(relative) != 1 || relative[0].Type != "storage" {
		t.Fatalf("relative = %+v", relative)
	}
	padded := hostdevsWithInvalidStorageBlockPath(`<domain><devices><hostdev type="storage"><source><block> /dev/disk </block></source></hostdev></devices></domain>`)
	if len(padded) != 1 || padded[0].Type != "storage" {
		t.Fatalf("padded = %+v", padded)
	}
	broken := hostdevsWithInvalidStorageBlockPath(`<domain><devices><hostdev type="storage"><source><block>/dev/disk
</block></source></hostdev></devices></domain>`)
	if len(broken) != 1 || broken[0].Type != "storage" {
		t.Fatalf("broken = %+v", broken)
	}
	nested := hostdevsWithInvalidStorageBlockPath(`<domain><devices><hostdev type="storage"><source><block><path>/dev/disk</path></block></source></hostdev></devices></domain>`)
	if len(nested) != 1 || nested[0].Type != "storage" {
		t.Fatalf("nested = %+v", nested)
	}
	mixed := hostdevsWithInvalidStorageBlockPath(`<domain><devices><hostdev type="storage"><source><block>/dev/disk</block></source></hostdev><hostdev type="storage"><source><block></block></source></hostdev><hostdev type="storage"><source protocol="vhost"/></hostdev><hostdev type="storage"><source><block>/dev/disk2</block></source></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "storage" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithInvalidStorageBlockPath(`<domain><devices><hostdev type="misc"><source><block></block></source></hostdev></devices></domain>`) != nil {
		t.Fatal("misc device was marked")
	}
	if hostdevsWithInvalidStorageBlockPath(`<domain><devices><hostdev type="scsi"><source><block>dev/disk</block></source></hostdev></devices></domain>`) != nil {
		t.Fatal("scsi device was marked")
	}
	if hostdevsWithInvalidStorageBlockPath(`<domain><devices><hostdev type="storage"><block>/dev/disk</block></hostdev></devices></domain>`) != nil {
		t.Fatal("block outside source was marked")
	}
	if hostdevsWithInvalidStorageBlockPath(`<domain><devices><hostdev type="storage"><source protocol="vhost"><block>/dev/disk</block></source></hostdev></devices></domain>`) != nil {
		t.Fatal("usable source block was marked because of protocol")
	}
	if hostdevsWithInvalidStorageBlockPath(`<domain><devices><disk type="block"><source><block></block></source></disk></devices></domain>`) != nil {
		t.Fatal("disk block was treated as a host device")
	}
	if hostdevsWithInvalidStorageBlockPath(`<domain><devices><filesystem type="block"><source><block></block></source></filesystem></devices></domain>`) != nil {
		t.Fatal("filesystem block was treated as a host device")
	}
	if hostdevsWithInvalidStorageBlockPath("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithInvalidStorageBlockPath("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevStorageBlockPath(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevStorageBlockPath": []missingHostdevStorageBlockPath{{Type: "storage"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevstorageblockpath", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备块路径", "storage", "source", "block", "绝对路径", "不改设备", "data-tip", "没有写明直通设备类型", "不显示路径"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, hidden := range []string{"/dev/", "disk"} {
		if strings.Contains(body, hidden) {
			t.Fatalf("rendered path fragment %s", hidden)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevstorageblockpath", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 source 的 block") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备块路径已是绝对路径，没有填写 block，不是 storage 直通，没有直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
