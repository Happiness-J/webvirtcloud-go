package web

import (
	"os"
	"strings"
	"testing"
)

func TestCommandPaletteMarkupScriptAndStyle(t *testing.T) {
	page, err := os.ReadFile("templates/base.html")
	if err != nil {
		t.Fatal(err)
	}
	body := string(page)
	for _, want := range []string{
		`id="palette-open"`,
		`id="palette-open-mobile"`,
		`id="command-palette"`,
		`class="palette-backdrop" data-palette-close`,
		`id="palette-query"`,
		`id="palette-list"`,
		`aria-modal="true"`,
		`href="/hosts"`,
		`href="/vms"`,
		`href="/users"`,
		`href="/images"`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("command palette markup missing %s", want)
		}
	}
	if strings.Count(body, `id="command-palette"`) != 1 {
		t.Fatal("command palette is not limited to the signed-in shell")
	}

	scriptBytes, err := os.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(scriptBytes)
	for _, want := range []string{
		"const commandPalette",
		"{label: '概览', href: '/', keys: 'dashboard 概览'}",
		"{label: '主机', href: '/hosts', keys: 'hosts 主机'}",
		"{label: '虚拟机', href: '/vms', keys: 'vms 虚拟机'}",
		"{label: '用户', href: '/users', keys: 'users 用户 ldap'}",
		"document.querySelector('#app-nav a[href=\"' + item.href + '\"]",
		"(event.metaKey || event.ctrlKey)",
		"event.key.toLowerCase() === 'k'",
		"event.key === 'Escape'",
		"event.key === 'ArrowDown'",
		"event.key === 'ArrowUp'",
		"event.key === 'Enter'",
		"window.location.assign",
		"const paletteComposing = (event) => event.isComposing || event.keyCode === 229;",
		"if (jobCenter && !jobCenter.hidden) return;",
		"document.querySelectorAll('#job-center [data-job-close]').forEach((close) => close.click());",
		"const close = commandPalette.querySelector('[data-palette-close]');",
		"if (jobCenter && !jobCenter.hidden && jobOpen) jobOpen.focus();",
		"if (editable && event.target !== paletteQuery && commandPalette.hidden) return;",
		"data-palette-close",
		"paletteQuery.addEventListener('input'",
		"const focusable = (node) => {",
		"commandPalette.contains(node)",
		"box.width > 0 && box.height > 0",
		"paletteReturn = focusable(document.activeElement) ? document.activeElement : null;",
		"const fallback = Array.from(document.querySelectorAll('.palette-open')).find(focusable);",
		"const back = focusable(paletteReturn) ? paletteReturn : fallback;",
		"paletteReturn = null;",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("command palette script missing %s", want)
		}
	}

	css, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	style := string(css)
	for _, want := range []string{
		".palette { position: fixed; inset: 0; z-index: 50;",
		"border-radius: var(--radius-lg);",
		".palette-query { margin-bottom: 8px; border-radius: var(--radius); }",
		`.palette-list a[aria-selected="true"], .palette-list a:focus { background: var(--panel-2); color: var(--ink);`,
		".palette-open {",
		"border-radius: 6px;",
		"--radius-sm: 6px;",
		"--radius: 10px;",
		"--radius-lg: 12px;",
		"transition: background-color 150ms ease, box-shadow 150ms ease;",
		".bottom-nav { grid-template-columns: repeat(5, minmax(0, 1fr)); }",
		".palette-dialog, .palette-list a { transition: none; }",
	} {
		if !strings.Contains(style, want) {
			t.Fatalf("command palette style missing %s", want)
		}
	}
	reduced := style[strings.LastIndex(style, "@media (prefers-reduced-motion: reduce)"):]
	if !strings.Contains(reduced, ".palette-dialog, .palette-list a { transition: none; }") {
		t.Fatal("command palette motion is not disabled for reduced motion")
	}
}
