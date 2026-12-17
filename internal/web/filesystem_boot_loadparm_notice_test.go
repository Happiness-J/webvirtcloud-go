package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFilesystemsWithInvalidBootLoadparm(t *testing.T) {
	if filesystemsWithInvalidBootLoadparm(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a filesystem was marked")
	}
	if filesystemsWithInvalidBootLoadparm(`<domain><devices><filesystem type="mount"><target dir="share"/><boot order="1"/></filesystem></devices></domain>`) != nil {
		t.Fatal("omitted loadparm was marked")
	}
	if filesystemsWithInvalidBootLoadparm(`<domain><devices><filesystem type="mount"><target dir="share"/><boot order="1" loadparm="PROMPT 1"/></filesystem></devices></domain>`) != nil {
		t.Fatal("valid loadparm was marked")
	}
	empty := filesystemsWithInvalidBootLoadparm(`<domain><devices><filesystem type="mount"><target dir="share"/><boot order="1" loadparm=""/></filesystem></devices></domain>`)
	if len(empty) != 1 || empty[0].Label != "share" {
		t.Fatalf("empty loadparm = %+v", empty)
	}
	blank := filesystemsWithInvalidBootLoadparm(`<domain><devices><filesystem type="mount"><target dir="  data  "/><boot loadparm="   "/></filesystem></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "data" {
		t.Fatalf("blank loadparm = %+v", blank)
	}
	for _, value := range []string{"PROMPT 1", "1.2", "ABCDEFGH"} {
		if filesystemsWithInvalidBootLoadparm(`<domain><devices><filesystem type="mount"><target dir="share"/><boot order="2" loadparm="`+value+`"/></filesystem></devices></domain>`) != nil {
			t.Fatalf("valid loadparm %q was marked", value)
		}
	}
	for _, value := range []string{"ABCDEFGHI", "bad_parm", "a/b", " lead", "trail "} {
		got := filesystemsWithInvalidBootLoadparm(`<domain><devices><filesystem type="mount"><target dir="share"/><boot loadparm="` + value + `"/></filesystem></devices></domain>`)
		if len(got) != 1 || got[0].Label != "share" {
			t.Fatalf("invalid loadparm %q = %+v", value, got)
		}
		if strings.Contains(got[0].Label, strings.TrimSpace(value)) {
			t.Fatalf("label leaked loadparm %q", value)
		}
	}
	unnamed := filesystemsWithInvalidBootLoadparm(`<domain><devices><filesystem><boot loadparm=""/></filesystem></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	mixed := filesystemsWithInvalidBootLoadparm(`<domain><devices><filesystem type="mount"><target dir="good"/><boot order="1" loadparm="OK"/></filesystem><filesystem type="mount"><target dir="nested"><boot loadparm="nope"/></target></filesystem><filesystem type="bind"><target dir="bad"/><boot loadparm="too-long"/></filesystem></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "bad" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if strings.Contains(mixed[0].Label, "too-long") {
		t.Fatal("mixed result leaked loadparm")
	}
	if filesystemsWithInvalidBootLoadparm(`<domain><devices><filesystem type="mount"><target dir="share"/></filesystem><interface type="bridge"><boot order="1" loadparm=""/></interface></devices></domain>`) != nil {
		t.Fatal("an interface boot loadparm was treated as a filesystem")
	}
	if filesystemsWithInvalidBootLoadparm(`<domain><devices><filesystem type="mount"><target dir="share"/><boot order=""/></filesystem></devices></domain>`) != nil {
		t.Fatal("boot order without loadparm was treated as the loadparm")
	}
	if filesystemsWithInvalidBootLoadparm(`<domain><filesystem type="mount"><target dir="share"/><boot loadparm=""/></filesystem></domain>`) != nil {
		t.Fatal("filesystem outside devices was marked")
	}
	if filesystemsWithInvalidBootLoadparm("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if filesystemsWithInvalidBootLoadparm("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingFilesystemBootLoadparm(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingFilesystemBootLoadparms": []missingFilesystemBootLoadparm{{Label: "share"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystembootloadparm", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文件系统启动参数", "loadparm", "1 到 8 位", "不显示参数", "不改文件系统", "data-tip", "没有写明文件系统启动顺序", "share", "未写标识"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "PROMPT") || strings.Contains(body, "too-long") {
		t.Fatal("rendered notice showed a loadparm")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystembootloadparm", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些文件系统已填写 boot loadparm") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "文件系统启动参数已写成 1 到 8 位字母、数字、点或空格，没有填写 loadparm，没有文件系统，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
