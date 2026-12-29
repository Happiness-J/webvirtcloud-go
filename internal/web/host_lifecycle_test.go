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

func TestHostAddDuplicateAndDeleteFlow(t *testing.T) {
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
	password := "host-lifecycle-pass"
	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.CreateUser(ctx, store.User{ID: id.New("user"), Username: adminName, PasswordHash: hash, Role: "admin"}); err != nil {
		t.Fatal(err)
	}
	admin := loginTestUser(t, ts.URL, adminName, password)

	hostName := "flow-" + strings.ReplaceAll(id.New(""), "-", "")[:8]
	status, _, final := admin.request(http.MethodPost, "/hosts/new", url.Values{
		"_csrf": {admin.csrf("/hosts/new")}, "name": {hostName}, "uri": {"qemu:///system"},
		"description": {"isolated lifecycle host"}, "enabled": {"1"},
	})
	if status != http.StatusOK || !strings.Contains(final, "/hosts/host_") || !strings.Contains(final, "type=ok") {
		t.Fatalf("create host status=%d final=%s", status, final)
	}
	hostPath := strings.Split(final, "?")[0]
	status, body, _ := admin.request(http.MethodGet, "/hosts", nil)
	if status != http.StatusOK || !strings.Contains(body, hostName) {
		t.Fatalf("host list status=%d listed=%v", status, strings.Contains(body, hostName))
	}
	status, body, _ = admin.request(http.MethodGet, hostPath, nil)
	if status != http.StatusOK || !strings.Contains(body, hostName) || !strings.Contains(body, "虚拟机清单为空，可以删除这条连接配置") {
		t.Fatalf("host detail status=%d name=%v empty=%v", status, strings.Contains(body, hostName), strings.Contains(body, "虚拟机清单为空，可以删除这条连接配置"))
	}

	status, _, final = admin.request(http.MethodPost, "/hosts/new", url.Values{
		"_csrf": {admin.csrf("/hosts/new")}, "name": {hostName}, "uri": {"qemu:///system"}, "enabled": {"1"},
	})
	if status != http.StatusOK || !strings.Contains(final, "/hosts/new") || !strings.Contains(final, url.QueryEscape("主机名称已存在")) {
		t.Fatalf("duplicate host status=%d final=%s", status, final)
	}
	stored, err := db.ListHosts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	matches := 0
	for _, host := range stored {
		if host.Name == hostName {
			matches++
		}
	}
	if matches != 1 {
		t.Fatalf("stored hosts named %s = %d, want 1", hostName, matches)
	}

	status, _, final = admin.request(http.MethodPost, hostPath+"/delete", url.Values{
		"_csrf": {admin.csrf(hostPath)}, "confirm": {"yes"}, "ack": {"yes"},
	})
	if status != http.StatusOK || !strings.HasPrefix(final, "/hosts?") || !strings.Contains(final, url.QueryEscape("主机配置已删除")) {
		t.Fatalf("delete host status=%d final=%s", status, final)
	}
	status, body, _ = admin.request(http.MethodGet, "/hosts", nil)
	if status != http.StatusOK || strings.Contains(body, hostName) {
		t.Fatalf("host remained listed after delete status=%d", status)
	}
	status, body, _ = admin.request(http.MethodPost, hostPath+"/delete", url.Values{
		"_csrf": {admin.csrf("/hosts")}, "confirm": {"yes"}, "ack": {"yes"},
	})
	if status != http.StatusNotFound || !strings.Contains(body, "主机不存在") || strings.Contains(body, "服务异常") {
		t.Fatalf("repeat delete status=%d missing=%v server=%v", status, strings.Contains(body, "主机不存在"), strings.Contains(body, "服务异常"))
	}
}
