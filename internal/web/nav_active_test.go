package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestTopNavMarksOnlyTheCurrentAuditOrWebhookPage(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		nav  string
		tmpl string
		want string
		skip string
	}{
		{name: "audit", nav: "audit", tmpl: "audit", want: `class="active" href="/audit"`, skip: `class="active" href="/webhooks"`},
		{name: "webhooks", nav: "webhooks", tmpl: "webhooks", want: `class="active" href="/webhooks"`, skip: `class="active" href="/audit"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			page := pageData{
				Title: tc.name,
				Nav:   tc.nav,
				CSRF:  "csrf",
				User:  &store.User{Username: "operator", Role: "operator"},
			}
			if tc.tmpl == "audit" {
				page.Data = auditPageData{ExportURL: "/audit/export"}
			} else {
				page.Data = map[string]any{
					"Deliveries": []store.WebhookDelivery{},
					"Counts":     webhookStatusCounts(nil),
					"Status":     "",
					"Enabled":    false,
					"Signed":     false,
				}
			}
			var rendered strings.Builder
			if err := templates[tc.tmpl].ExecuteTemplate(&rendered, "base", page); err != nil {
				t.Fatal(err)
			}
			body := rendered.String()
			if strings.Count(body, `class="active"`) != 1 {
				t.Fatalf("active class count = %d, want 1\n%s", strings.Count(body, `class="active"`), body)
			}
			if !strings.Contains(body, tc.want) {
				t.Fatalf("missing %s", tc.want)
			}
			if strings.Contains(body, tc.skip) {
				t.Fatalf("also marked %s", tc.skip)
			}
		})
	}
}

func TestAccountPageMarksOnlyTheUsernameLink(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{
		Title: "修改密码",
		Nav:   "account",
		CSRF:  "csrf",
		User:  &store.User{Username: "ops-demo", Role: "admin"},
	}
	var rendered strings.Builder
	if err := templates["account_password"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	want := `class="active" aria-current="page" href="/account/security"`
	if strings.Count(body, `class="active"`) != 1 {
		t.Fatalf("active class count = %d, want 1\n%s", strings.Count(body, `class="active"`), body)
	}
	if strings.Count(body, `aria-current="page"`) != 1 {
		t.Fatalf("aria-current count = %d, want 1", strings.Count(body, `aria-current="page"`))
	}
	if !strings.Contains(body, want) {
		t.Fatalf("missing %s", want)
	}
	if strings.Contains(body, `class="active" href="/"`) || strings.Contains(body, `class="active" href="/hosts"`) {
		t.Fatal("a top nav item is also active")
	}
}

func TestStatusNameLabelsAnActiveNetwork(t *testing.T) {
	if got := statusName("active"); got != "运行中" {
		t.Fatalf("statusName(active) = %q, want 运行中", got)
	}
	if got := statusName("running"); got != "运行中" {
		t.Fatalf("statusName(running) = %q", got)
	}
	if got := statusName("inactive"); got != "停止" {
		t.Fatalf("statusName(inactive) = %q", got)
	}
}
