package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutClipboard(t *testing.T) {
	if graphicsWithoutClipboard(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if graphicsWithoutClipboard(`<domain><devices><graphics type="spice"><streaming mode="maybe"></streaming></graphics></devices></domain>`) {
		t.Fatal("graphics without a clipboard element was marked")
	}
	if graphicsWithoutClipboard(`<domain><devices><graphics type="spice" compression="auto"></graphics></devices></domain>`) {
		t.Fatal("graphics without a clipboard element was marked")
	}
	if !graphicsWithoutClipboard(`<domain><devices><graphics type="spice"><clipboard></clipboard></graphics></devices></domain>`) {
		t.Fatal("clipboard without copypaste was not marked")
	}
	if !graphicsWithoutClipboard(`<domain><devices><graphics type="spice"><clipboard copypaste=""></clipboard></graphics></devices></domain>`) {
		t.Fatal("blank clipboard copypaste was not marked")
	}
	if !graphicsWithoutClipboard(`<domain><devices><graphics type="spice"><clipboard copypaste="  "></clipboard></graphics></devices></domain>`) {
		t.Fatal("padded blank clipboard copypaste was not marked")
	}
	for _, value := range []string{"maybe", "on", "off", "true", "false", "auto"} {
		if !graphicsWithoutClipboard(`<domain><devices><graphics type="spice"><streaming mode="filter"></streaming><clipboard copypaste="` + value + `"></clipboard></graphics></devices></domain>`) {
			t.Fatalf("clipboard copypaste %q was not marked", value)
		}
	}
	for _, value := range []string{"yes", "no", " Yes ", "NO"} {
		if graphicsWithoutClipboard(`<domain><devices><graphics type="spice"><clipboard copypaste="` + value + `"></clipboard></graphics></devices></domain>`) {
			t.Fatalf("known clipboard copypaste %q was marked", value)
		}
	}
	if !graphicsWithoutClipboard(`<domain><devices><graphics type="vnc"><clipboard copypaste="yes"></clipboard></graphics><graphics type="spice"><clipboard copypaste="maybe"></clipboard></graphics></devices></domain>`) {
		t.Fatal("a second console with an invalid clipboard copypaste was not marked")
	}
	if graphicsWithoutClipboard("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if graphicsWithoutClipboard("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingGraphicsClipboard(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsClipboard": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsclipboard", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台剪贴板", "clipboard", "copypaste", "yes", "no", "不改控制台", "data-tip", "没有写明图形控制台视频流"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsclipboard", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "剪贴板开关已写成 yes 或 no") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
