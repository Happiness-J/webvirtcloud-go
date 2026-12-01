package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingAPICEOI(t *testing.T) {
	if !missingAPICEOI(`<domain><features><apic state="on"/></features></domain>`) {
		t.Fatal("apic on without eoi was not marked")
	}
	if !missingAPICEOI(`<domain><features><apic state="ON" eoi=""/></features></domain>`) {
		t.Fatal("uppercase apic on with blank eoi was not marked")
	}
	if !missingAPICEOI(`<domain><features><apic state=" on " eoi=" off "/></features></domain>`) {
		t.Fatal("padded apic on with eoi off was not marked")
	}
	if !missingAPICEOI(`<domain><features><apic state="on" eoi="yes"/></features></domain>`) {
		t.Fatal("apic eoi written as yes was not marked")
	}
	if !missingAPICEOI(`<domain><features><acpi state="on"/><apic state="on"/><ioapic driver="kvm"/></features></domain>`) {
		t.Fatal("acpi and kvm ioapic with apic eoi unset were not marked")
	}
	if missingAPICEOI(`<domain><features><apic state="on" eoi="on"/></features></domain>`) {
		t.Fatal("apic eoi on was marked")
	}
	if missingAPICEOI(`<domain><features><apic state="ON" eoi=" ON "/></features></domain>`) {
		t.Fatal("padded uppercase apic eoi on was marked")
	}
	if missingAPICEOI(`<domain><features><apic state="off"/></features></domain>`) {
		t.Fatal("apic off without eoi was marked")
	}
	if missingAPICEOI(`<domain><features><apic state="off" eoi="off"/></features></domain>`) {
		t.Fatal("apic off with eoi off was marked")
	}
	if missingAPICEOI(`<domain><features><apic/></features></domain>`) {
		t.Fatal("apic without state on was marked")
	}
	if missingAPICEOI(`<domain><features><acpi state="on"/></features></domain>`) {
		t.Fatal("features without apic were marked")
	}
	if missingAPICEOI(`<domain><features></features></domain>`) {
		t.Fatal("empty features were marked")
	}
	if missingAPICEOI(`<domain></domain>`) {
		t.Fatal("missing features were marked")
	}
	if missingAPICEOI("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if missingAPICEOI("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingAPICEOI(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingAPICEOI": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingapiceoi", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"APIC 没有打开中断结束优化", "eoi", "on", "不改特性", "data-tip", "中断结束", "没有打开 APIC"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingapiceoi", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "中断结束优化已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
