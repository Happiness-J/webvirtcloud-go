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
