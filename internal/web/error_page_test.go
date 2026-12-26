package web

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestErrorPageRecoveryStaysOnAUsablePage(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	server := &Server{
		tmpl: templates,
		log:  slog.New(slog.NewTextHandler(io.Discard, nil)),
	}

	signedOut := httptest.NewRecorder()
	server.notFound(signedOut, httptest.NewRequest(http.MethodGet, "http://panel.example/missing-page", nil))
	if signedOut.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", signedOut.Code)
	}
	body := signedOut.Body.String()
	for _, want := range []string{"页面不存在", "请求的地址不存在。", `href="/login"`, "返回登录"} {
		if !strings.Contains(body, want) {
			t.Fatalf("signed-out 404 missing %q", want)
		}
	}
	if strings.Contains(body, `href="/"`) || strings.Contains(body, "返回首页") {
		t.Fatal("signed-out error still offers the protected home page")
	}
	for _, leak := range []string{"goroutine", ".go:", "/home/", "panic"} {
		if strings.Contains(body, leak) {
			t.Fatalf("signed-out 404 leaked %q", leak)
		}
	}

	signedIn := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "http://panel.example/missing-page", nil)
	request = request.WithContext(withSession(request.Context(), store.Session{User: store.User{Username: "viewer", Role: "viewer"}}))
	server.renderError(signedIn, request, http.StatusForbidden, "权限不足", "当前账号没有执行此操作的权限。")
	if signedIn.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", signedIn.Code)
	}
	signedInBody := signedIn.Body.String()
	if !strings.Contains(signedInBody, "权限不足") || !strings.Contains(signedInBody, `href="/"`) || !strings.Contains(signedInBody, "返回首页") {
		t.Fatalf("signed-in error lost its home link: %s", signedInBody)
	}
	if strings.Contains(signedInBody, `href="/login"`) {
		t.Fatal("signed-in error sent the user back to login")
	}

	conflict := httptest.NewRecorder()
	server.renderHostDisabled(conflict, request)
	if conflict.Code != http.StatusConflict || !strings.Contains(conflict.Body.String(), "主机已禁用") || !strings.Contains(conflict.Body.String(), "启用后才能") {
		t.Fatalf("conflict page = %d %s", conflict.Code, conflict.Body.String())
	}

	var detail strings.Builder
	page := pageData{Title: "web", Flash: "启动顺序冲突", FlashType: "error", Data: map[string]any{"VMWarnings": "虚拟机基本信息仍可查看"}}
	if err := templates["vm_detail"].ExecuteTemplate(&detail, "vmwarnings", page); err != nil {
		t.Fatal(err)
	}
	detailBody := detail.String()
	if !strings.Contains(page.Flash, "启动顺序冲突") || !strings.Contains(detailBody, "虚拟机基本信息仍可查看") || !strings.Contains(detailBody, "flash warn") {
		t.Fatalf("action error or read warning was hidden: %s", detailBody)
	}

	bad := httptest.NewRecorder()
	server.renderError(bad, request, http.StatusBadRequest, "请求无效", "无法解析提交的数据。")
	if bad.Code != http.StatusBadRequest || !strings.Contains(bad.Body.String(), "请求无效") || !strings.Contains(bad.Body.String(), "无法解析提交的数据。") {
		t.Fatalf("bad request page = %d %s", bad.Code, bad.Body.String())
	}
	for _, status := range []int{http.StatusForbidden, http.StatusNotFound, http.StatusConflict, http.StatusBadRequest, http.StatusInternalServerError} {
		signed := httptest.NewRecorder()
		server.renderError(signed, request, status, "边界", "说明")
		if !strings.Contains(signed.Body.String(), `href="/"`) || strings.Contains(signed.Body.String(), `href="/login"`) {
			t.Fatalf("signed-in %d left the signed-in navigation", status)
		}
		anon := httptest.NewRecorder()
		server.renderError(anon, httptest.NewRequest(http.MethodGet, "http://panel.example/missing", nil), status, "边界", "说明")
		if strings.Contains(anon.Body.String(), `href="/"`) || !strings.Contains(anon.Body.String(), `href="/login"`) {
			t.Fatalf("signed-out %d offered the protected home page", status)
		}
	}
}

func TestUnknownAPIPathUsesJSONNotFound(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	server := &Server{
		tmpl: templates,
		log:  slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	api := httptest.NewRecorder()
	server.routes().ServeHTTP(api, httptest.NewRequest(http.MethodGet, "http://panel.example/api/v1/missing", nil))
	if api.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", api.Code)
	}
	if got := api.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
	var response apiErrorResponse
	if err := json.Unmarshal(api.Body.Bytes(), &response); err != nil {
		t.Fatalf("api body = %s", api.Body.String())
	}
	if response.Code != "not_found" || response.Error == "" || strings.Contains(api.Body.String(), "页面不存在") || strings.Contains(api.Body.String(), "<html") {
		t.Fatalf("api not found = %#v body=%s", response, api.Body.String())
	}

	page := httptest.NewRecorder()
	server.routes().ServeHTTP(page, httptest.NewRequest(http.MethodGet, "http://panel.example/missing-page", nil))
	if page.Code != http.StatusNotFound || !strings.Contains(page.Body.String(), "页面不存在") || strings.Contains(page.Body.String(), `"code"`) {
		t.Fatalf("page not found = %d %s", page.Code, page.Body.String())
	}
}

func TestUnexpectedErrorUsesThePublicPageAndAPIShape(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	server := &Server{
		tmpl: templates,
		log:  slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	handler := server.recoverer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("before commit")
	}))

	page := httptest.NewRecorder()
	pageStatus := &statusWriter{ResponseWriter: page, status: http.StatusOK}
	handler.ServeHTTP(pageStatus, httptest.NewRequest(http.MethodGet, "http://panel.example/hosts", nil))
	if page.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", page.Code)
	}
	pageBody := page.Body.String()
	for _, want := range []string{"服务异常", "操作未能完成，请查看服务日志。", `href="/login"`} {
		if !strings.Contains(pageBody, want) {
			t.Fatalf("500 page missing %q: %s", want, pageBody)
		}
	}
	for _, leak := range []string{"before commit", "goroutine", ".go:", "/home/"} {
		if strings.Contains(pageBody, leak) {
			t.Fatalf("500 page leaked %q", leak)
		}
	}

	api := httptest.NewRecorder()
	apiStatus := &statusWriter{ResponseWriter: api, status: http.StatusOK}
	handler.ServeHTTP(apiStatus, httptest.NewRequest(http.MethodGet, "http://panel.example/api/v1/hosts", nil))
	if api.Code != http.StatusInternalServerError {
		t.Fatalf("api status = %d, want 500", api.Code)
	}
	if got := api.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
	var response apiErrorResponse
	if err := json.Unmarshal(api.Body.Bytes(), &response); err != nil {
		t.Fatalf("api body = %s", api.Body.String())
	}
	if response.Code != "internal_error" || response.Error == "" || strings.Contains(api.Body.String(), "before commit") {
		t.Fatalf("api error = %#v body=%s", response, api.Body.String())
	}
}

func TestSignedInPanicKeepsTheSignedInErrorPage(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	server := &Server{
		tmpl: templates,
		log:  slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	handler := server.recoverer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r = r.WithContext(withSession(r.Context(), store.Session{User: store.User{Username: "operator", Role: "operator"}}))
		noteServedRequest(r)
		panic("before commit")
	}))

	page := httptest.NewRecorder()
	pageStatus := &statusWriter{ResponseWriter: page, status: http.StatusOK}
	handler.ServeHTTP(pageStatus, httptest.NewRequest(http.MethodGet, "http://panel.example/hosts", nil))
	if page.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", page.Code)
	}
	body := page.Body.String()
	for _, want := range []string{"服务异常", "操作未能完成，请查看服务日志。", `href="/"`, "返回首页", ">operator<", "运维"} {
		if !strings.Contains(body, want) {
			t.Fatalf("signed-in 500 missing %q: %s", want, body)
		}
	}
	if strings.Contains(body, `href="/login"`) || strings.Contains(body, "返回登录") {
		t.Fatal("signed-in 500 sent the user back to login")
	}
	for _, leak := range []string{"before commit", "goroutine", ".go:", "/home/"} {
		if strings.Contains(body, leak) {
			t.Fatalf("signed-in 500 leaked %q", leak)
		}
	}
}

func TestJobListEmptyStateDistinguishesStatusFilter(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	filtered := pageData{Title: "任务", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Jobs": []store.Job{}, "Stats": store.QueueStats{}, "Page": 1, "Status": "failed",
	}}
	var rendered strings.Builder
	if err := templates["jobs"].ExecuteTemplate(&rendered, "base", filtered); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	if !strings.Contains(body, "没有符合筛选的任务") || !strings.Contains(body, `href="/jobs"`) {
		t.Fatalf("filtered job empty state missing: %s", body)
	}
	if strings.Contains(body, "任务队列是空的") {
		t.Fatal("a status filter still said the queue itself is empty")
	}
	empty := pageData{Title: "任务", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Jobs": []store.Job{}, "Stats": store.QueueStats{}, "Page": 1,
	}}
	rendered.Reset()
	if err := templates["jobs"].ExecuteTemplate(&rendered, "base", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "任务队列是空的") || strings.Contains(rendered.String(), "没有符合筛选的任务") {
		t.Fatalf("unfiltered empty jobs page used the wrong copy: %s", rendered.String())
	}
	ignored := pageData{Title: "任务", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Jobs": []store.Job{{ID: "job-1", Label: "开机", Status: "succeeded"}}, "Stats": store.QueueStats{}, "Page": 1, "StatusIgnored": true,
	}}
	rendered.Reset()
	if err := templates["jobs"].ExecuteTemplate(&rendered, "base", ignored); err != nil {
		t.Fatal(err)
	}
	body = rendered.String()
	if !strings.Contains(body, "这个任务状态筛选无效") || !strings.Contains(body, "开机") {
		t.Fatalf("ignored status filter hid the queue or the notice: %s", body)
	}
}
