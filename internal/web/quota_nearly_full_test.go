package web

import (
	"errors"
	"strings"
	"testing"

	"webvirtcloud-go/internal/auth"
	"webvirtcloud-go/internal/store"
)

func TestQuotaNearlyFullAtEightyPercent(t *testing.T) {
	quota := store.UserQuota{MaxVMs: 10, MaxVCPUs: 10, MaxMemoryGB: 10, MaxDiskGB: 10}
	got := quotaNearlyFull(store.Usage{VMs: 8, VCPUs: 7, MemoryGB: 10, DiskGB: 0}, quota)
	if strings.Join(got, ",") != "虚拟机,内存" {
		t.Fatalf("items = %#v", got)
	}
	if len(quotaNearlyFull(store.Usage{}, store.UserQuota{})) != 0 {
		t.Fatal("a zero limit was treated as nearly full")
	}
}

func TestNearlyFullQuotasSkipsLookupErrors(t *testing.T) {
	users := []store.User{{ID: "full", Username: "full"}, {ID: "broken", Username: "broken"}, {ID: "spare", Username: "spare"}}
	got := nearlyFullQuotas(users,
		func(userID string) (store.UserQuota, error) {
			if userID == "broken" {
				return store.UserQuota{}, errors.New("unavailable")
			}
			return store.UserQuota{MaxVMs: 5}, nil
		},
		func(userID string) (store.Usage, error) {
			if userID == "full" {
				return store.Usage{VMs: 4}, nil
			}
			return store.Usage{}, nil
		})
	if len(got) != 1 || got[0].Username != "full" || strings.Join(got[0].Items, ",") != "虚拟机" {
		t.Fatalf("accounts = %#v", got)
	}
}

func TestUsersPageRendersNearlyFullQuotas(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "users", CSRF: "csrf", User: &store.User{Role: "admin"}, Data: map[string]any{
		"Users": []userRow{}, "Page": 1, "HasNext": false, "LDAP": auth.PublicView{}, "LDAPEditable": false, "Webhook": true, "WebhookSigned": true,
		"NearlyFull": []nearlyFullQuota{{UserID: "user-1", Username: "full", Items: []string{"虚拟机", "磁盘"}}},
	}}
	var rendered strings.Builder
	if err := templates["users"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"配额快用完", "full", "虚拟机", "磁盘", "不改配额", "/users/user-1/access", "已签名", "X-WVC-Signature"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s", want)
		}
	}
	if strings.Contains(body, "WVC_WEBHOOK_TOKEN") || strings.Contains(body, "WVC_WEBHOOK_SECRET=") {
		t.Fatal("users page rendered a webhook credential")
	}
	if strings.Contains(body, `name="bind_password" type="password" value="`) && !strings.Contains(body, `name="bind_password" type="password" value=""`) {
		t.Fatal("users page echoed a directory bind password")
	}
}

func TestUsersPageShowsUnsignedWebhookWhenDisabled(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "users", CSRF: "csrf", User: &store.User{Role: "admin"}, Data: map[string]any{
		"Users": []userRow{}, "Page": 1, "HasNext": false, "LDAP": auth.PublicView{}, "LDAPEditable": false, "Webhook": false, "WebhookSigned": false,
		"NearlyFull": []nearlyFullQuota{},
	}}
	var rendered strings.Builder
	if err := templates["users"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"未启用", "未签名", "WVC_WEBHOOK_URL", "页面不保存"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s", want)
		}
	}
	if strings.Contains(body, "已启用") || strings.Contains(body, "已签名") {
		t.Fatal("disabled unsigned webhook was marked enabled or signed")
	}
	page.Data.(map[string]any)["Webhook"] = true
	rendered.Reset()
	if err := templates["users"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body = rendered.String()
	if !strings.Contains(body, "已启用") || !strings.Contains(body, "未签名") || strings.Contains(body, "已签名") {
		t.Fatal("enabled webhook without a signing secret did not stay unsigned")
	}
}
