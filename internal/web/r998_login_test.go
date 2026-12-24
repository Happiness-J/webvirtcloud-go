package web

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"webvirtcloud-go/internal/audit"
	"webvirtcloud-go/internal/auth"
	"webvirtcloud-go/internal/command"
	"webvirtcloud-go/internal/config"
	"webvirtcloud-go/internal/id"
	"webvirtcloud-go/internal/secret"
	"webvirtcloud-go/internal/store"
)

func TestR998LoginAndEmptyBoundaries(t *testing.T) {
	ctx := context.Background()
	db := newR998Store(t, "a")
	keyDir := t.TempDir()
	if err := os.Chmod(keyDir, 0o700); err != nil {
		t.Fatal(err)
	}
	cipher, err := secret.LoadOrCreate(filepath.Join(keyDir, "master.key"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		SessionTTL: time.Hour, CommandTimeout: 5 * time.Second, MaxTimeout: time.Minute,
		MasterKeyFile: filepath.Join(keyDir, "master.key"), ImageDir: t.TempDir(),
		VirshBin: "/usr/bin/true", MaxOutputBytes: 1 << 20, MaxArgs: 32, MaxStdinBytes: 1 << 20,
		ConsoleTokenTTL: time.Minute, LoginWindow: time.Minute, LoginMaxFailures: 5, LoginIPMaxFailures: 40, LoginGlobalMaxFailures: 200,
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	runner := command.NewRunner(cfg)
	server, err := New(cfg, db, cipher, runner, audit.New(db, log), log)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(server.routes())
	defer ts.Close()
	password := "isolated-password"
	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	user := store.User{ID: id.New("user"), Username: "r998", PasswordHash: hash, Role: "admin"}
	if err := db.CreateUser(ctx, user); err != nil {
		t.Fatal(err)
	}
	client := newKeepClient(t, ts.URL)
	status, body, final := client.follow(http.MethodGet, "/login?next="+url.QueryEscape("/hosts?q=1"), nil)
	if status != http.StatusOK || !strings.Contains(body, `value="/hosts?q=1"`) {
		t.Fatalf("in-site next missing status=%d final=%s", status, final)
	}
	for _, raw := range []string{"https://example.invalid/hosts", "//example.invalid/hosts", "/\\hosts", "/%2e%2e/users", "/hosts/%00", "/%252e%252e/users"} {
		_, body, _ = client.follow(http.MethodGet, "/login?next="+url.QueryEscape(raw), nil)
		if strings.Contains(body, raw) || strings.Contains(body, "example.invalid") {
			t.Fatalf("unsafe next kept for %s", raw)
		}
	}
	_, body, _ = client.follow(http.MethodGet, "/login?next="+url.QueryEscape("/%252Fhosts"), nil)
	if strings.Contains(body, "/hosts") && strings.Contains(body, `name="next" value="/`) && strings.Contains(body, "%252F") {
		t.Fatalf("double-encoded next kept: %s", body)
	}
	csrf := client.csrf("/login?next=" + url.QueryEscape("/hosts"))
	status, body, final = client.follow(http.MethodPost, "/login", url.Values{"_csrf": {csrf}, "username": {"r998"}, "password": {"wrong-password"}, "next": {"/hosts"}})
	if status != http.StatusUnauthorized || !strings.Contains(body, "不正确") || !strings.Contains(body, `value="/hosts"`) {
		t.Fatalf("wrong password status=%d final=%s", status, final)
	}
	for i := 0; i < 4; i++ {
		csrf = client.csrf("/login")
		client.follow(http.MethodPost, "/login", url.Values{"_csrf": {csrf}, "username": {"r998"}, "password": {"wrong-password"}})
	}
	csrf = client.csrf("/login")
	status, body, _ = client.follow(http.MethodPost, "/login", url.Values{"_csrf": {csrf}, "username": {"r998"}, "password": {password}})
	if status != http.StatusTooManyRequests || !strings.Contains(body, "尝试次数过多") {
		t.Fatalf("sixth attempt status=%d body has lock=%v", status, strings.Contains(body, "尝试次数过多"))
	}
	csrf = client.csrf("/login")
	status, body, _ = client.follow(http.MethodPost, "/login", url.Values{"_csrf": {"stale"}, "username": {"r998"}, "password": {password}, "next": {"/hosts"}})
	if status != http.StatusForbidden || !strings.Contains(body, "登录表单已过期") || !strings.Contains(body, `value="/hosts"`) {
		t.Fatalf("expired form status=%d", status)
	}
}

func newR998Store(t *testing.T, suffix string) *store.Store {
	t.Helper()
	base := r998DSN(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, base)
	if err != nil {
		t.Skip("isolated test database is not available")
	}
	schema := "r998_" + suffix
	if _, err := conn.Exec(ctx, `DROP SCHEMA IF EXISTS `+schema+` CASCADE`); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, `CREATE SCHEMA `+schema); err != nil {
		t.Fatal(err)
	}
	conn.Close(ctx)
	parsed, err := url.Parse(base)
	if err != nil {
		t.Fatal(err)
	}
	q := parsed.Query()
	q.Set("search_path", schema)
	parsed.RawQuery = q.Encode()
	db, err := store.Open(context.Background(), parsed.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	return db
}

type keepClient struct {
	t      *testing.T
	base   string
	client *http.Client
}

func newKeepClient(t *testing.T, base string) *keepClient {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &keepClient{t: t, base: base, client: &http.Client{Jar: jar, Timeout: 10 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}}}
}

func (c *keepClient) follow(method, path string, form url.Values) (int, string, string) {
	c.t.Helper()
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequest(method, c.base+path, body)
	if err != nil {
		c.t.Fatal(err)
	}
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	res, err := c.client.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(raw), res.Header.Get("Location")
}

func (c *keepClient) csrf(path string) string {
	c.t.Helper()
	_, body, _ := c.follow(http.MethodGet, path, nil)
	const marker = `name="_csrf" value="`
	i := strings.Index(body, marker)
	if i < 0 {
		c.t.Fatalf("csrf missing on %s", path)
	}
	rest := body[i+len(marker):]
	j := strings.Index(rest, `"`)
	return rest[:j]
}

func TestR998SessionEmptyAndDisabled(t *testing.T) {
	ctx := context.Background()
	db := newR998Store(t, "b")
	keyDir := t.TempDir()
	if err := os.Chmod(keyDir, 0o700); err != nil {
		t.Fatal(err)
	}
	cipher, err := secret.LoadOrCreate(filepath.Join(keyDir, "master.key"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		SessionTTL: time.Hour, CommandTimeout: 5 * time.Second, MaxTimeout: time.Minute,
		MasterKeyFile: filepath.Join(keyDir, "master.key"), ImageDir: t.TempDir(),
		VirshBin: "/usr/bin/true", MaxOutputBytes: 1 << 20, MaxArgs: 32, MaxStdinBytes: 1 << 20,
		ConsoleTokenTTL: time.Minute, LoginWindow: time.Minute, LoginMaxFailures: 5,
		LoginIPMaxFailures: 40, LoginGlobalMaxFailures: 200,
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	server, err := New(cfg, db, cipher, command.NewRunner(cfg), audit.New(db, log), log)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(server.routes())
	defer ts.Close()
	password := "isolated-password"
	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	admin := store.User{ID: id.New("user"), Username: "r998b", PasswordHash: hash, Role: "admin"}
	viewer := store.User{ID: id.New("user"), Username: "r998v", PasswordHash: hash, Role: "viewer"}
	if err := db.CreateUser(ctx, admin); err != nil || db.CreateUser(ctx, viewer) != nil {
		t.Fatal(err)
	}
	client := newKeepClient(t, ts.URL)
	csrf := client.csrf("/login?next=" + url.QueryEscape("/cluster"))
	status, body, final := client.follow(http.MethodPost, "/login", url.Values{"_csrf": {csrf}, "username": {"r998b"}, "password": {password}, "next": {"/cluster"}})
	if status != http.StatusSeeOther || final != "/cluster" {
		t.Fatalf("login redirect status=%d final=%s", status, final)
	}
	status, body, _ = client.follow(http.MethodGet, "/", nil)
	if status != http.StatusOK || !strings.Contains(body, "开始首次运行") {
		t.Fatalf("empty dashboard missing status=%d has=%v", status, strings.Contains(body, "开始首次运行"))
	}
	status, body, _ = client.follow(http.MethodGet, "/setup", nil)
	if status != http.StatusOK || !strings.Contains(body, "首次运行") {
		t.Fatalf("setup status=%d", status)
	}
	status, body, _ = client.follow(http.MethodGet, "/hosts/missing", nil)
	if status != http.StatusNotFound || !strings.Contains(body, "主机不存在") {
		t.Fatalf("missing host status=%d", status)
	}
	status, body, _ = client.follow(http.MethodGet, "/audit?since=not-a-date", nil)
	if status != http.StatusBadRequest || !strings.Contains(body, "YYYY-MM-DD") {
		t.Fatalf("bad date status=%d", status)
	}
	sealed, err := cipher.SealFor("host:off", "qemu:///system")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.CreateHost(ctx, store.Host{ID: "off", Name: "off", URICiphertext: sealed, Enabled: false}); err != nil {
		t.Fatal(err)
	}
	status, body, _ = client.follow(http.MethodGet, "/hosts/off/storage", nil)
	if status != http.StatusConflict || !strings.Contains(body, "已禁用") {
		t.Fatalf("disabled storage status=%d", status)
	}
	status, body, _ = client.follow(http.MethodGet, "/api/v1/hosts", nil)
	if status != http.StatusOK || !strings.HasPrefix(strings.TrimSpace(body), "{") || strings.Contains(body, "<html") {
		t.Fatalf("api json status=%d body=%s", status, body)
	}
	csrf = client.csrf("/cluster")
	status, _, final = client.follow(http.MethodPost, "/logout", url.Values{"_csrf": {csrf}})
	if status != http.StatusSeeOther || !strings.HasPrefix(final, "/login") {
		t.Fatalf("logout status=%d final=%s", status, final)
	}
	status, _, final = client.follow(http.MethodGet, "/cluster", nil)
	if status != http.StatusSeeOther || !strings.Contains(final, "/login") {
		t.Fatalf("logged out session still accepted status=%d final=%s", status, final)
	}
	viewerClient := newKeepClient(t, ts.URL)
	csrf = viewerClient.csrf("/login")
	status, _, final = viewerClient.follow(http.MethodPost, "/login", url.Values{"_csrf": {csrf}, "username": {"r998v"}, "password": {password}})
	if status != http.StatusSeeOther || final != "/" {
		t.Fatalf("viewer login status=%d final=%s", status, final)
	}
	status, body, _ = viewerClient.follow(http.MethodGet, "/cluster", nil)
	if status != http.StatusForbidden || !strings.Contains(body, "权限不足") {
		t.Fatalf("viewer cluster status=%d", status)
	}
	status, body, _ = viewerClient.follow(http.MethodPost, "/hosts/off/vms/demo/action", url.Values{"action": {"start"}})
	if status != http.StatusForbidden {
		t.Fatalf("viewer action status=%d", status)
	}
	status, body, _ = viewerClient.follow(http.MethodGet, "/images", nil)
	if status != http.StatusOK || !strings.Contains(body, "镜像库") || strings.Contains(body, `action="/images/fetch"`) {
		t.Fatalf("viewer image page status=%d fetch=%v", status, strings.Contains(body, `action="/images/fetch"`))
	}
	adminClient := newKeepClient(t, ts.URL)
	csrf = adminClient.csrf("/login")
	status, _, _ = adminClient.follow(http.MethodPost, "/login", url.Values{"_csrf": {csrf}, "username": {"r998b"}, "password": {password}})
	if status != http.StatusSeeOther {
		t.Fatalf("relogin status=%d", status)
	}
	conn, err := pgx.Connect(ctx, r998DSN(t))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, `DELETE FROM r998_b.sessions`); err != nil {
		t.Fatal(err)
	}
	conn.Close(ctx)
	csrf = "stale"
	status, body, final = adminClient.follow(http.MethodPost, "/hosts/off/edit", url.Values{"_csrf": {csrf}, "name": {"off"}})
	if status != http.StatusSeeOther || !strings.Contains(final, "/login") {
		t.Fatalf("expired session write status=%d final=%s", status, final)
	}
}

func r998DSN(t *testing.T) string {
	t.Helper()
	if value := os.Getenv("WVC_TEST_DATABASE_URL"); value != "" {
		return value
	}
	return "postgres://wvc:wvc@127.0.0.1:55433/wvc_test?sslmode=disable"
}
