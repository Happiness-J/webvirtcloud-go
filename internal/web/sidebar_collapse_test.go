package web

import (
	"os"
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestSidebarCollapseControlStaysOnDesktop(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{
		Title: "概览",
		Nav:   "dashboard",
		CSRF:  "csrf",
		User:  &store.User{Username: "ops", Role: "admin"},
		Data:  dashboardData{},
	}
	var rendered strings.Builder
	if err := templates["dashboard"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	if !strings.Contains(body, `id="sidebar-collapse"`) || !strings.Contains(body, `aria-label="折叠侧栏"`) {
		t.Fatal("desktop shell has no sidebar collapse control")
	}
	if strings.Contains(body, `aria-label="账号安全"`) {
		t.Fatal("account link gained a duplicate accessible name")
	}
	for _, item := range []struct{ label, icon string }{
		{"概览", "home"}, {"虚拟机", "vm"}, {"主机", "host"}, {"集群调度", "cluster"}, {"镜像库", "image"},
		{"任务", "job"}, {"审计", "audit"}, {"Webhook", "hook"}, {"用户 / LDAP", "user"}, {"OpenAPI", "api"},
	} {
		needle := `title="` + item.label + `" data-icon="` + item.icon + `" aria-label="` + item.label + `"`
		if !strings.Contains(body, needle) {
			t.Fatalf("nav item %s has no collapsed icon", item.label)
		}
	}

	css, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	style := string(css)
	for _, rule := range []string{
		".sidebar-collapse {",
		"body.sidebar-collapsed .sidebar { width: 64px; flex-basis: 64px; }",
		"@media (max-width: 960px)",
		".sidebar-collapse { display: none; }",
		"@media (prefers-reduced-motion: reduce)",
		".sidebar, .sidebar-collapse, main.container { transition: none; }",
	} {
		if !strings.Contains(style, rule) {
			t.Fatalf("sidebar CSS missing %s", rule)
		}
	}
	narrowAt := strings.LastIndex(style, "@media (max-width: 960px)")
	if narrowAt < 0 || !strings.Contains(style[narrowAt:], ".sidebar-collapse { display: none; }") {
		t.Fatal("collapse control stays visible inside the mobile drawer breakpoint")
	}

	script, err := os.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	js := string(script)
	for _, piece := range []string{
		"localStorage.getItem('wvc-sidebar')",
		"localStorage.setItem('wvc-sidebar', next ? 'collapsed' : 'expanded')",
		"document.body.classList.toggle('sidebar-collapsed', collapsed)",
		"event.key !== 'Escape'",
		"navToggle.focus()",
		"aria-label",
	} {
		if !strings.Contains(js, piece) {
			t.Fatalf("sidebar script missing %s", piece)
		}
	}
}
