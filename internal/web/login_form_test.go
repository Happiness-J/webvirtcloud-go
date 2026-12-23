package web

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"webvirtcloud-go/internal/config"
)

func TestExpiredLoginFormKeepsAFreshFormAndNext(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	server := &Server{
		cfg:  config.Config{},
		tmpl: templates,
		log:  slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	form := url.Values{
		"_csrf":    {"stale-login-token"},
		"username": {"admin"},
		"password": {"not-used"},
		"next":     {"/hosts/host_1?page=2"},
	}
	request := httptest.NewRequest(http.MethodPost, "http://panel.example/login", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: legacyLoginCSRFCookie, Value: "current-login-token"})
	recorder := httptest.NewRecorder()

	server.login(recorder, request)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", recorder.Code)
	}
	body := recorder.Body.String()
	for _, want := range []string{
		"登录表单已过期，请重新填写后提交。",
		`action="/login"`,
		`name="username"`,
		`name="password"`,
		`name="totp"`,
		`name="next" value="/hosts/host_1?page=2"`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("expired login form missing %q:\n%s", want, body)
		}
	}
	for _, unwanted := range []string{"返回登录", "返回首页", "用户名、密码或账号状态不正确"} {
		if strings.Contains(body, unwanted) {
			t.Fatalf("expired login form used the wrong recovery: %q", unwanted)
		}
	}
	cookie := recorder.Result().Cookies()
	var fresh string
	for _, item := range cookie {
		if item.Name == legacyLoginCSRFCookie && item.Value != "" && item.MaxAge >= 0 {
			fresh = item.Value
		}
	}
	if len(fresh) < 20 || fresh == "current-login-token" {
		t.Fatal("expired login did not issue a fresh form token")
	}
	if !strings.Contains(body, `name="_csrf" value="`+fresh+`"`) {
		t.Fatal("fresh form token was not written into the login form")
	}
}

func TestWrongPasswordKeepsLoginForm(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	rendered := httptest.NewRecorder()
	server := &Server{
		cfg:  config.Config{},
		tmpl: templates,
		log:  slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	request := httptest.NewRequest(http.MethodPost, "http://panel.example/login", strings.NewReader(url.Values{"next": {"https://evil.example/hosts"}}.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	server.renderLoginMessage(rendered, request, "用户名、密码或账号状态不正确。")
	if rendered.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rendered.Code)
	}
	body := rendered.Body.String()
	if !strings.Contains(body, "用户名、密码或账号状态不正确。") || !strings.Contains(body, `action="/login"`) {
		t.Fatalf("wrong password lost the login form: %s", body)
	}
	if strings.Contains(body, "evil.example") || strings.Contains(body, `name="next" value="http`) {
		t.Fatal("wrong password preserved an external next destination")
	}
}
