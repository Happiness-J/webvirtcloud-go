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

func TestRolePermissionFlowRefusesAdminActionsAndRevokedLogins(t *testing.T) {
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
	fakeVirsh, err := filepath.Abs("../../testdata/fake-virsh")
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		SessionTTL: time.Hour, CommandTimeout: 5 * time.Second, MaxTimeout: time.Minute,
		MasterKeyFile: "unused", VirshBin: fakeVirsh, QemuImgBin: "wvc-missing-qemu-img",
		QemuIOBin: "wvc-missing-qemu-io", QemuNbdBin: "wvc-missing-qemu-nbd", MaxOutputBytes: 1024 * 1024,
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

	suffix := strings.ReplaceAll(id.New(""), "-", "")[:8]
	adminName := "flow_admin_" + suffix
	operatorName := "flow_op_" + suffix
	viewerName := "flow_view_" + suffix
	adminPassword := "flow-admin-password"
	operatorPassword := "flow-operator-password"
	viewerPassword := "flow-viewer-password"
	for _, user := range []struct{ name, password, role string }{
		{adminName, adminPassword, "admin"},
		{operatorName, operatorPassword, "operator"},
		{viewerName, viewerPassword, "viewer"},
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
	hostName := "flow-" + suffix
	status, _, final := admin.request(http.MethodPost, "/hosts/new", url.Values{
		"_csrf": {admin.csrf("/hosts/new")}, "name": {hostName}, "uri": {"qemu:///system"}, "enabled": {"1"},
	})
	if status != http.StatusOK || !strings.Contains(final, "/hosts/") {
		t.Fatalf("create host status=%d final=%s", status, final)
	}
	hosts, err := db.ListHosts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var host store.Host
	for _, item := range hosts {
		if item.Name == hostName {
			host = item
		}
	}
	if host.ID == "" {
		t.Fatal("host was not stored")
	}
	operatorUser, err := db.GetUserByUsername(ctx, operatorName)
	if err != nil {
		t.Fatal(err)
	}
	viewerUser, err := db.GetUserByUsername(ctx, viewerName)
	if err != nil {
		t.Fatal(err)
	}

	allowed := []string{"/", "/hosts", "/vms", "/images", "/jobs", "/account/password", "/account/security"}
	deniedGets := []string{"/users", "/users/new", "/platform", "/setup"}
	for _, account := range []struct {
		name     string
		client   *testHTTP
		auditOK  bool
		hostsNav bool
	}{
		{name: operatorName, client: loginTestUser(t, ts.URL, operatorName, operatorPassword), auditOK: true},
		{name: viewerName, client: loginTestUser(t, ts.URL, viewerName, viewerPassword)},
	} {
		for _, path := range allowed {
			status, body, _ := account.client.request(http.MethodGet, path, nil)
			if status != http.StatusOK {
				t.Fatalf("%s GET %s status=%d", account.name, path, status)
			}
			if strings.Contains(body, `href="/users"`) || strings.Contains(body, `href="/platform"`) || strings.Contains(body, `href="/setup"`) {
				t.Fatalf("%s nav leaked an admin page on %s", account.name, path)
			}
		}
		for _, path := range deniedGets {
			status, body, _ := account.client.request(http.MethodGet, path, nil)
			if status != http.StatusForbidden || !strings.Contains(body, "权限不足") || !strings.Contains(body, "当前账号没有执行此操作的权限") {
				t.Fatalf("%s GET %s status=%d forbidden=%v", account.name, path, status, strings.Contains(body, "权限不足"))
			}
		}
		status, body, _ := account.client.request(http.MethodGet, "/audit", nil)
		if account.auditOK {
			if status != http.StatusOK {
				t.Fatalf("%s audit status=%d", account.name, status)
			}
		} else if status != http.StatusForbidden || !strings.Contains(body, "权限不足") {
			t.Fatalf("%s audit status=%d", account.name, status)
		}
		csrf := account.client.csrf("/")
		status, body, _ = account.client.request(http.MethodPost, "/users/new", url.Values{
			"_csrf": {csrf}, "username": {"should-not-" + account.name}, "password": {"long-enough-password"}, "role": {"admin"},
		})
		if status != http.StatusForbidden || !strings.Contains(body, "权限不足") {
			t.Fatalf("%s create user status=%d", account.name, status)
		}
		status, body, _ = account.client.request(http.MethodPost, "/users/"+viewerUser.ID+"/disabled", url.Values{
			"_csrf": {csrf}, "disabled": {"1"},
		})
		if status != http.StatusForbidden || !strings.Contains(body, "权限不足") {
			t.Fatalf("%s disable user status=%d", account.name, status)
		}
		status, body, _ = account.client.request(http.MethodPost, "/users/ldap", url.Values{
			"_csrf": {csrf}, "intent": {"save"}, "url": {"ldap://127.0.0.1:389"}, "enabled": {"1"},
		})
		if status != http.StatusForbidden || !strings.Contains(body, "权限不足") {
			t.Fatalf("%s ldap settings status=%d", account.name, status)
		}
		status, body, _ = account.client.request(http.MethodPost, "/platform/export", url.Values{"_csrf": {csrf}})
		if status != http.StatusForbidden || !strings.Contains(body, "权限不足") {
			t.Fatalf("%s platform export status=%d", account.name, status)
		}
		status, body, _ = account.client.request(http.MethodPost, "/hosts/"+host.ID+"/delete", url.Values{
			"_csrf": {csrf}, "confirm": {"yes"}, "ack": {"yes"},
		})
		if status != http.StatusForbidden || !strings.Contains(body, "权限不足") || strings.Contains(body, "主机配置已删除") {
			t.Fatalf("%s host delete status=%d", account.name, status)
		}
	}

	if _, err := db.GetUserByUsername(ctx, "should-not-"+operatorName); !store.IsNotFound(err) {
		t.Fatalf("operator create changed users: %v", err)
	}
	if _, err := db.GetUserByUsername(ctx, "should-not-"+viewerName); !store.IsNotFound(err) {
		t.Fatalf("viewer create changed users: %v", err)
	}
	still, err := db.GetHost(ctx, host.ID)
	if err != nil || still.Name != hostName {
		t.Fatalf("host changed after denied deletes: %+v %v", still, err)
	}
	viewerStill, err := db.GetUserByID(ctx, viewerUser.ID)
	if err != nil || viewerStill.Disabled {
		t.Fatalf("viewer disable changed state: %+v %v", viewerStill, err)
	}
	operatorStill, err := db.GetUserByID(ctx, operatorUser.ID)
	if err != nil || operatorStill.Disabled || operatorStill.Role != "operator" {
		t.Fatalf("operator account changed: %+v %v", operatorStill, err)
	}

	operatorClient := loginTestUser(t, ts.URL, operatorName, operatorPassword)
	status, _, final = admin.request(http.MethodPost, "/users/"+operatorUser.ID+"/disabled", url.Values{
		"_csrf": {admin.csrf("/users")}, "disabled": {"1"},
	})
	if status != http.StatusOK || !strings.Contains(final, "ok") {
		t.Fatalf("admin disable status=%d final=%s", status, final)
	}
	status, _, final = operatorClient.request(http.MethodGet, "/", nil)
	if status != http.StatusOK || !strings.Contains(final, "/login") {
		t.Fatalf("disabled session status=%d final=%s", status, final)
	}
	again := newTestClient(t, ts.URL)
	status, body, final := again.request(http.MethodPost, "/login", url.Values{
		"_csrf": {again.csrf("/login")}, "username": {operatorName}, "password": {operatorPassword},
	})
	if status != http.StatusUnauthorized || !strings.Contains(body, "用户名、密码或账号状态不正确") || final != "/login" {
		t.Fatalf("disabled login status=%d final=%s", status, final)
	}

	status, _, final = admin.request(http.MethodPost, "/users/"+viewerUser.ID+"/delete", url.Values{
		"_csrf": {admin.csrf("/users")},
	})
	if status != http.StatusOK || !strings.Contains(final, "ok") {
		t.Fatalf("admin delete viewer status=%d final=%s", status, final)
	}
	deleted := newTestClient(t, ts.URL)
	status, body, final = deleted.request(http.MethodPost, "/login", url.Values{
		"_csrf": {deleted.csrf("/login")}, "username": {viewerName}, "password": {viewerPassword},
	})
	if status != http.StatusUnauthorized || !strings.Contains(body, "用户名、密码或账号状态不正确") || strings.Contains(body, viewerPassword) {
		t.Fatalf("deleted login status=%d", status)
	}
	if _, err := db.GetUserByID(ctx, viewerUser.ID); !store.IsNotFound(err) {
		t.Fatalf("deleted viewer still present: %v", err)
	}
}
