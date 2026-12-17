package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFilesystemsWithInvalidBootOrder(t *testing.T) {
	if filesystemsWithInvalidBootOrder(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a filesystem was marked")
	}
	if filesystemsWithInvalidBootOrder(`<domain><devices><filesystem type="mount"><source dir="/exports/share"/><target dir="share"/></filesystem></devices></domain>`) != nil {
		t.Fatal("omitted boot element was marked")
	}
	if filesystemsWithInvalidBootOrder(`<domain><devices><filesystem type="mount"><target dir="share"/><boot order="1"/></filesystem></devices></domain>`) != nil {
		t.Fatal("positive boot order was marked")
	}
	empty := filesystemsWithInvalidBootOrder(`<domain><devices><filesystem type="mount"><target dir="share"/><boot order=""/></filesystem></devices></domain>`)
	if len(empty) != 1 || empty[0].Label != "share" {
		t.Fatalf("empty order = %+v", empty)
	}
	blank := filesystemsWithInvalidBootOrder(`<domain><devices><filesystem type="mount"><target dir="  data  "/><boot order="  "/></filesystem></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "data" {
		t.Fatalf("blank order = %+v", blank)
	}
	for _, value := range []string{"0", "01", "first", "-1", " 2 ", "+3"} {
		got := filesystemsWithInvalidBootOrder(`<domain><devices><filesystem type="mount"><target dir="share"/><boot order="` + value + `"/></filesystem></devices></domain>`)
		if len(got) != 1 || got[0].Label != "share" {
			t.Fatalf("invalid order %q = %+v", value, got)
		}
		if strings.Contains(got[0].Label, value) {
			t.Fatalf("label leaked order %q", value)
		}
	}
	unnamed := filesystemsWithInvalidBootOrder(`<domain><devices><filesystem><boot order=""/></filesystem></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	mixed := filesystemsWithInvalidBootOrder(`<domain><devices><filesystem type="mount"><target dir="good"/><boot order="2"/></filesystem><filesystem type="mount"><target dir="plain"/></filesystem><filesystem type="bind"><target dir="bad"/><boot order="no"/></filesystem></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "bad" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if filesystemsWithInvalidBootOrder(`<domain><devices><filesystem type="mount"><target dir="share"/></filesystem><interface type="bridge"><boot order=""/></interface></devices></domain>`) != nil {
		t.Fatal("an interface boot order was treated as a filesystem")
	}
	if filesystemsWithInvalidBootOrder(`<domain><filesystem type="mount"><target dir="share"/><boot order=""/></filesystem></domain>`) != nil {
		t.Fatal("filesystem outside devices was marked")
	}
	if filesystemsWithInvalidBootOrder("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if filesystemsWithInvalidBootOrder("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingFilesystemBootOrder(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingFilesystemBootOrders": []missingFilesystemBootOrder{{Label: "share"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystembootorder", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文件系统启动顺序", "boot", "order", "正整数", "不改文件系统", "data-tip", "没有写明文件系统目标", "share", "未写标识"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystembootorder", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些文件系统已填写 boot") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "文件系统启动顺序已是正整数，没有填写 boot，没有文件系统，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
