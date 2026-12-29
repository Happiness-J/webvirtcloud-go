package web

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"webvirtcloud-go/internal/audit"
	"webvirtcloud-go/internal/auth"
	"webvirtcloud-go/internal/command"
	"webvirtcloud-go/internal/config"
	"webvirtcloud-go/internal/id"
	"webvirtcloud-go/internal/secret"
	"webvirtcloud-go/internal/store"
)

func TestUserCreateDuplicateDisableAndDeleteFlow(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	db := newIntegrationStore(t)
	keyDir := t.TempDir()
	if err := os.Chmod(keyDir, 0o700); err != nil {
		t.Fatal(err)
	}
	cipher, err := secret.LoadOrCreate(filepath.Join(keyDir, "master.key"))
	if err != nil {
		t.Fatal(err)
	}
	fakeVirsh := filepath.Join(t.TempDir(), "virsh")
	if err := os.WriteFile(fakeVirsh, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		SessionTTL: time.Hour, CommandTimeout: 30 * time.Second, MaxTimeout: time.Minute,
		MasterKeyFile: "unused", VirshBin: fakeVirsh, QemuImgBin: "qemu-img",
		QemuIOBin: "qemu-io", QemuNbdBin: "qemu-nbd", MaxOutputBytes: 1024 * 1024,
		MaxArgs: 128, MaxStdinBytes: 1024 * 1024, Workers: 1, ConsoleTokenTTL: time.Minute,
		LoginWindow: time.Minute, LoginMaxFailures: 10, LoginGlobalMaxFailures: 50,
		ImageDir: t.TempDir(),
	}
	runner := command.NewRunner(cfg)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	server, err := New(cfg, db, cipher, runner, audit.New(db, log), log)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(server.routes())
	t.Cleanup(ts.Close)

	adminName := "admin_" + strings.ReplaceAll(id.New(""), "-", "")[:8]
	adminPassword := "user-lifecycle-admin"
	hash, err := auth.HashPassword(adminPassword)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.CreateUser(ctx, store.User{ID: id.New("user"), Username: adminName, PasswordHash: hash, Role: "admin"}); err != nil {
		t.Fatal(err)
	}
	admin := loginTestUser(t, ts.URL, adminName, adminPassword)

	username := "flow-" + strings.ReplaceAll(id.New(""), "-", "")[:8]
	password := "user-lifecycle-viewer"
	status, _, final := admin.request(http.MethodPost, "/users/new", url.Values{
		"_csrf": {admin.csrf("/users/new")}, "username": {username}, "password": {password}, "role": {"viewer"},
	})
	if status != http.StatusOK || !strings.HasPrefix(final, "/users?") || !strings.Contains(final, url.QueryEscape("用户已创建")) {
		t.Fatalf("create user status=%d final=%s", status, final)
	}
	created, err := db.GetUserByUsername(ctx, username)
	if err != nil || created.Role != "viewer" || created.Disabled {
		t.Fatalf("stored user role=%s disabled=%v err=%v", created.Role, created.Disabled, err)
	}
	status, body, _ := admin.request(http.MethodGet, "/users", nil)
	if status != http.StatusOK || !strings.Contains(body, username) || strings.Contains(body, password) || strings.Contains(body, adminPassword) {
		t.Fatalf("user list status=%d listed=%v leaked=%v", status, strings.Contains(body, username), strings.Contains(body, password) || strings.Contains(body, adminPassword))
	}
	viewer := loginTestUser(t, ts.URL, username, password)

	status, _, final = admin.request(http.MethodPost, "/users/new", url.Values{
		"_csrf": {admin.csrf("/users/new")}, "username": {username}, "password": {password}, "role": {"viewer"}, "email": {"flow@example.invalid"},
	})
	if status != http.StatusOK || !strings.Contains(final, "/users/new") || !strings.Contains(final, url.QueryEscape("用户名已存在")) {
		t.Fatalf("duplicate user status=%d final=%s", status, final)
	}
	stored, err := db.ListUsers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	matches := 0
	for _, user := range stored {
		if user.Username == username {
			matches++
		}
	}
	if matches != 1 {
		t.Fatalf("stored users named %s = %d, want 1", username, matches)
	}

	status, _, final = admin.request(http.MethodPost, "/users/"+created.ID+"/disabled", url.Values{
		"_csrf": {admin.csrf("/users")}, "disabled": {"1"},
	})
	if status != http.StatusOK || !strings.HasPrefix(final, "/users?") || !strings.Contains(final, url.QueryEscape("账号状态已更新")) {
		t.Fatalf("disable user status=%d final=%s", status, final)
	}
	disabled, err := db.GetUserByUsername(ctx, username)
	if err != nil || !disabled.Disabled {
		t.Fatalf("user disabled=%v err=%v", disabled.Disabled, err)
	}
	status, body, final = viewer.request(http.MethodGet, "/", nil)
	if status != http.StatusOK || !strings.Contains(final, "/login") {
		t.Fatalf("disabled session status=%d final=%s", status, final)
	}
	rejected := newTestClient(t, ts.URL)
	status, body, _ = rejected.request(http.MethodPost, "/login", url.Values{
		"_csrf": {rejected.csrf("/login")}, "username": {username}, "password": {password},
	})
	if status != http.StatusUnauthorized || !strings.Contains(body, "用户名、密码或账号状态不正确") || strings.Contains(body, "服务异常") {
		t.Fatalf("disabled login status=%d rejected=%v server=%v", status, strings.Contains(body, "用户名、密码或账号状态不正确"), strings.Contains(body, "服务异常"))
	}

	status, _, final = admin.request(http.MethodPost, "/users/"+created.ID+"/delete", url.Values{
		"_csrf": {admin.csrf("/users")},
	})
	if status != http.StatusOK || !strings.HasPrefix(final, "/users?") || !strings.Contains(final, url.QueryEscape("用户已删除")) {
		t.Fatalf("delete user status=%d final=%s", status, final)
	}
	status, body, _ = admin.request(http.MethodGet, "/users", nil)
	if status != http.StatusOK || strings.Contains(body, username) {
		t.Fatalf("user remained listed after delete status=%d", status)
	}
	if _, err := db.GetUserByUsername(ctx, username); !store.IsNotFound(err) {
		t.Fatalf("deleted user lookup err=%v", err)
	}
	status, body, _ = admin.request(http.MethodPost, "/users/"+created.ID+"/delete", url.Values{
		"_csrf": {admin.csrf("/users")},
	})
	if status != http.StatusNotFound || !strings.Contains(body, "用户不存在") || strings.Contains(body, "服务异常") {
		t.Fatalf("repeat delete status=%d missing=%v server=%v", status, strings.Contains(body, "用户不存在"), strings.Contains(body, "服务异常"))
	}
}
