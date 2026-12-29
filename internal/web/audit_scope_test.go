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

func TestScopedOperatorAuditHidesOtherHosts(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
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
	cfg := config.Config{
		SessionTTL: time.Hour, CommandTimeout: 30 * time.Second, MaxTimeout: time.Minute,
		MasterKeyFile: "unused", VirshBin: "virsh", QemuImgBin: "qemu-img",
		QemuIOBin: "qemu-io", QemuNbdBin: "qemu-nbd", MaxOutputBytes: 1024 * 1024,
		MaxArgs: 128, MaxStdinBytes: 1024 * 1024, Workers: 1, ConsoleTokenTTL: time.Minute,
		LoginWindow: time.Minute, LoginMaxFailures: 10, LoginGlobalMaxFailures: 50,
		ImageDir: t.TempDir(),
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	server, err := New(cfg, db, cipher, command.NewRunner(cfg), audit.New(db, log), log)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(server.routes())
	t.Cleanup(ts.Close)

	adminName := "admin_" + strings.ReplaceAll(id.New(""), "-", "")[:8]
	operatorName := "op_" + strings.ReplaceAll(id.New(""), "-", "")[:8]
	adminPassword := "admin-audit-scope-password"
	operatorPassword := "operator-audit-scope-password"
	for _, user := range []struct{ name, password, role string }{
		{adminName, adminPassword, "admin"},
		{operatorName, operatorPassword, "operator"},
	} {
		hash, hashErr := auth.HashPassword(user.password)
		if hashErr != nil {
			t.Fatal(hashErr)
		}
		if err := db.CreateUser(ctx, store.User{ID: id.New("user"), Username: user.name, PasswordHash: hash, Role: user.role}); err != nil {
			t.Fatal(err)
		}
	}
	admin := loginTestUser(t, ts.URL, adminName, adminPassword)
	csrf := admin.csrf("/")
	var hosts []store.Host
	for _, name := range []string{id.New("host"), id.New("host")} {
		status, _, final := admin.request(http.MethodPost, "/hosts/new", url.Values{
			"_csrf": {csrf}, "name": {name}, "uri": {"qemu:///system"}, "enabled": {"1"},
		})
		if status != http.StatusOK || !strings.Contains(final, "/hosts") {
			t.Fatalf("create host %s status=%d final=%s", name, status, final)
		}
	}
	listed, err := db.ListHosts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) < 2 {
		t.Fatalf("hosts = %d, want at least 2", len(listed))
	}
	hosts = listed[:2]
	secretMarker := "other-host-audit-" + hosts[1].ID
	if err := db.AddAudit(ctx, store.Audit{ActorName: "outsider", Action: "vm.start", HostID: hosts[1].ID, VMName: "hidden-guest", Detail: map[string]any{"marker": secretMarker}}); err != nil {
		t.Fatal(err)
	}
	ownMarker := "own-host-audit-" + hosts[0].ID
	if err := db.AddAudit(ctx, store.Audit{ActorName: "insider", Action: "vm.shutdown", HostID: hosts[0].ID, VMName: "visible-guest", Detail: map[string]any{"marker": ownMarker}}); err != nil {
		t.Fatal(err)
	}
	accountMarker := "account-audit-no-host"
	if err := db.AddAudit(ctx, store.Audit{ActorName: "account", Action: "auth.login", Detail: map[string]any{"marker": accountMarker}}); err != nil {
		t.Fatal(err)
	}

	operatorUser := updatedViewer(t, db, operatorName)
	if err := db.GrantHostAccess(ctx, operatorUser.ID, hosts[0].ID); err != nil {
		t.Fatal(err)
	}
	operator := loginTestUser(t, ts.URL, operatorName, operatorPassword)
	status, body, _ := operator.request(http.MethodGet, "/audit", nil)
	if status != http.StatusOK {
		t.Fatalf("audit page status=%d", status)
	}
	if strings.Contains(body, secretMarker) || strings.Contains(body, "hidden-guest") || strings.Contains(body, "outsider") || strings.Contains(body, hosts[1].ID) || strings.Contains(body, hosts[1].Name) {
		t.Fatal("scoped audit page leaked the other host")
	}
	if !strings.Contains(body, ownMarker) || !strings.Contains(body, accountMarker) {
		t.Fatal("scoped audit page dropped the granted host or an account event")
	}
	status, body, _ = operator.request(http.MethodGet, "/audit/export", nil)
	if status != http.StatusOK || !strings.Contains(body, "操作代码") {
		t.Fatalf("audit export status=%d", status)
	}
	if strings.Contains(body, secretMarker) || strings.Contains(body, "hidden-guest") {
		t.Fatal("scoped audit export leaked the other host")
	}
	if !strings.Contains(body, ownMarker) || !strings.Contains(body, accountMarker) {
		t.Fatal("scoped audit export dropped the granted host or an account event")
	}
	status, body, _ = operator.request(http.MethodGet, "/audit?host="+url.QueryEscape(hosts[1].ID), nil)
	if status != http.StatusForbidden || strings.Contains(body, secretMarker) {
		t.Fatalf("other host filter status=%d leaked=%v", status, strings.Contains(body, secretMarker))
	}

	adminPage, adminBody, _ := admin.request(http.MethodGet, "/audit", nil)
	if adminPage != http.StatusOK || !strings.Contains(adminBody, secretMarker) || !strings.Contains(adminBody, ownMarker) || !strings.Contains(adminBody, hosts[1].Name) {
		t.Fatal("admin audit page no longer shows every host")
	}
}
