package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInputsWithoutGrab(t *testing.T) {
	if inputsWithoutGrab(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without an input device was marked")
	}
	if inputsWithoutGrab(`<domain><devices><input type="mouse" bus="ps2"></input></devices></domain>`) {
		t.Fatal("input without grab was marked")
	}
	if !inputsWithoutGrab(`<domain><devices><input type="mouse" grab=""></input></devices></domain>`) {
		t.Fatal("empty grab was not marked")
	}
	if !inputsWithoutGrab(`<domain><devices><input type="keyboard" grab="  "></input></devices></domain>`) {
		t.Fatal("blank grab was not marked")
	}
	if !inputsWithoutGrab(`<domain><devices><input type="tablet" grab="other"></input></devices></domain>`) {
		t.Fatal("unknown grab was not marked")
	}
	for _, value := range []string{"all", "mouse", " All "} {
		if inputsWithoutGrab(`<domain><devices><input type="mouse" grab="` + value + `"></input></devices></domain>`) {
			t.Fatalf("%s was marked", value)
		}
	}
	if !inputsWithoutGrab(`<domain><devices><input type="mouse" grab="all"></input><input type="keyboard" grab="maybe"></input></devices></domain>`) {
		t.Fatal("one unknown grab among known values was not marked")
	}
	if inputsWithoutGrab("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if inputsWithoutGrab("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingInputGrab(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingInputGrab": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinginputgrab", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明输入设备抓取", "grab", "不改设备", "data-tip", "没有写明输入设备类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinginputgrab", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有输入设备，但 grab") {
		t.Fatal("empty data rendered the missing notice")
	}
}
