package web

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"webvirtcloud-go/internal/auth"
	"webvirtcloud-go/internal/store"
)

func TestUsersPageShowsLocalAndDirectoryAccountsWithoutSecrets(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "users", CSRF: "csrf", User: &store.User{Role: "admin"}, Data: map[string]any{
		"Users": []userRow{
			{User: store.User{ID: "local-1", Username: "local-admin", Role: "admin", AuthSource: "local"}},
			{User: store.User{ID: "dir-1", Username: "dir-reader", Role: "viewer", AuthSource: "ldap"}},
		},
		"Page": 1, "HasNext": false,
		"LDAP": auth.PublicView{
			Enabled: true, URL: "ldap://127.0.0.1:389", BindDN: "cn=service,dc=example,dc=com",
			BindSecret: true, BaseDN: "ou=people,dc=example,dc=com", UserFilter: "(uid=%s)", Timeout: "5s",
		},
		"LDAPEditable": true, "Webhook": false, "WebhookSigned": false,
	}}
	var rendered strings.Builder
	if err := templates["users"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"local-admin", "dir-reader", ">本地<", ">目录<", "ldap://127.0.0.1:389", "已配置，留空表示保持不变", "保存目录设置", "测试连接"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s", want)
		}
	}
	if strings.Contains(body, "super-secret") || strings.Contains(body, `type="password" value="cn=`) {
		t.Fatal("directory secret was rendered")
	}
	if !strings.Contains(body, `name="bind_password" type="password" value=""`) {
		t.Fatal("bind password field was not empty")
	}
}

func TestLDAPSettingsRejectRemoteAddressAndKeepSecretUnset(t *testing.T) {
	if err := validateLDAPSettings(auth.LDAPConfig{Enabled: true, URL: "ldap://203.0.113.10:389", BaseDN: "dc=example,dc=com", UserFilter: "(uid=%s)"}); err == nil || !strings.Contains(err.Error(), "本机") {
		t.Fatalf("remote address error = %v", err)
	}
	if err := validateLDAPSettings(auth.LDAPConfig{Enabled: true, URL: "ldap://127.0.0.1:389", BaseDN: "dc=example,dc=com", UserFilter: "(uid=%s)"}); err != nil {
		t.Fatal(err)
	}
	if err := validateLDAPSettings(auth.LDAPConfig{URL: "not a directory"}); err == nil || !strings.Contains(err.Error(), "目录地址") {
		t.Fatalf("disabled invalid address error = %v", err)
	}
	if err := validateLDAPSettings(auth.LDAPConfig{}); err != nil {
		t.Fatalf("empty disabled settings = %v", err)
	}
	if got := ldapPublicError(errors.New("连接 LDAP 失败: dial tcp 127.0.0.1:389: connect: connection refused")); got != "无法连接到目录服务器" {
		t.Fatalf("public error = %q", got)
	}
}

func TestDirectoryLoginFailureIsDistinct(t *testing.T) {
	if !ldapDirectoryUnavailable(errors.New("连接 LDAP 失败: refused")) {
		t.Fatal("connection failure was treated as a bad password")
	}
	if ldapDirectoryUnavailable(errors.New("LDAP 登录失败")) {
		t.Fatal("rejected directory password was treated as an outage")
	}
}

func TestDisabledAuthenticatorStillShowsSettings(t *testing.T) {
	authn, err := auth.NewLDAPAuthenticator(auth.LDAPConfig{URL: "ldap://127.0.0.1:389", BaseDN: "dc=example,dc=com"})
	if err != nil {
		t.Fatal(err)
	}
	view := authn.View()
	if view.Enabled || view.URL != "ldap://127.0.0.1:389" || view.BindSecret {
		t.Fatalf("view = %#v", view)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := authn.TestServiceBind(ctx); err == nil || !strings.Contains(err.Error(), "未启用") {
		t.Fatalf("disabled test = %v", err)
	}
}

func TestLDAPFailureLogsOmitSubmittedSecret(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	server := &Server{log: logger, ldap: &auth.LDAPAuthenticator{}}
	request := httptest.NewRequest(http.MethodPost, "/login", nil)
	_, err := server.loginLDAP(request, "diruser", "submitted-directory-secret", "203.0.113.10")
	if err == nil {
		t.Fatal("expected directory failure")
	}
	logged := buf.String()
	if strings.Contains(logged, "submitted-directory-secret") || strings.Contains(err.Error(), "submitted-directory-secret") {
		t.Fatalf("secret leaked: log=%q err=%v", logged, err)
	}
	if !strings.Contains(logged, "diruser") || !strings.Contains(logged, "LDAP 未启用") {
		t.Fatalf("log = %q", logged)
	}
}
