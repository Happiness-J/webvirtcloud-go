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

func TestIsolatedPageTourEmptyStatesPermissionsAndValidation(t *testing.T) {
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
	runner := command.NewRunner(cfg)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	server, err := New(cfg, db, cipher, runner, audit.New(db, log), log)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(server.routes())
	t.Cleanup(ts.Close)

	adminName := "tour_admin_" + strings.ReplaceAll(id.New(""), "-", "")[:8]
	viewerName := "tour_view_" + strings.ReplaceAll(id.New(""), "-", "")[:8]
	adminPassword := "admin-page-tour-password"
	viewerPassword := "viewer-page-tour-password"
	for _, user := range []struct{ name, password, role string }{
		{adminName, adminPassword, "admin"},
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

	anon := newTestClient(t, ts.URL)
	status, body, final := anon.request(http.MethodGet, "/", nil)
	if status != http.StatusOK || !strings.Contains(final, "/login") || strings.Contains(body, "基础设施概览") {
		t.Fatalf("anonymous home status=%d final=%s", status, final)
	}

	viewer := loginTestUser(t, ts.URL, viewerName, viewerPassword)
	admin := loginTestUser(t, ts.URL, adminName, adminPassword)

	for _, path := range []string{"/", "/hosts", "/vms", "/images", "/jobs", "/account/password", "/account/security"} {
		status, body, _ := viewer.request(http.MethodGet, path, nil)
		if status != http.StatusOK {
			t.Fatalf("viewer GET %s status=%d", path, status)
		}
		if strings.Contains(body, `href="/users"`) || strings.Contains(body, `href="/audit"`) || strings.Contains(body, `href="/cluster"`) {
			t.Fatalf("viewer nav leaked a restricted page on %s", path)
		}
	}
	status, body, _ = viewer.request(http.MethodGet, "/", nil)
	for _, want := range []string{"基础设施概览", "尚未添加计算主机", "没有启用的计算主机", "还没有任务", "只读"} {
		if !strings.Contains(body, want) {
			t.Fatalf("dashboard missing %q", want)
		}
	}
	if strings.Contains(body, `href="/hosts/new"`) || strings.Contains(body, `href="/setup"`) {
		t.Fatalf("viewer dashboard offered host creation new=%v setup=%v", strings.Contains(body, `href="/hosts/new"`), strings.Contains(body, `href="/setup"`))
	}
	status, body, _ = viewer.request(http.MethodGet, "/hosts", nil)
	if !strings.Contains(body, "还没有计算主机") {
		t.Fatalf("hosts empty state missing: status=%d", status)
	}
	status, body, _ = viewer.request(http.MethodGet, "/vms", nil)
	if !strings.Contains(body, "还没有可管理的主机") {
		t.Fatalf("vm empty state missing: status=%d", status)
	}
	status, body, _ = viewer.request(http.MethodGet, "/images", nil)
	if !strings.Contains(body, "镜像库还是空的") {
		t.Fatalf("image empty state missing: status=%d", status)
	}
	status, body, _ = viewer.request(http.MethodGet, "/jobs?status=failed", nil)
	if !strings.Contains(body, "没有符合筛选的任务") {
		t.Fatalf("job filter empty state missing: status=%d", status)
	}
	for _, path := range []string{"/users", "/audit", "/webhooks", "/setup", "/cluster", "/hosts/new", "/users/new", "/platform"} {
		status, body, _ := viewer.request(http.MethodGet, path, nil)
		if status != http.StatusForbidden || !strings.Contains(body, "权限不足") {
			t.Fatalf("viewer GET %s status=%d body has forbidden=%v", path, status, strings.Contains(body, "权限不足"))
		}
	}

	status, body, _ = admin.request(http.MethodGet, "/", nil)
	for _, want := range []string{`href="/setup"`, "最近审计", `href="/users"`, `href="/audit"`} {
		if status != http.StatusOK || !strings.Contains(body, want) {
			t.Fatalf("admin dashboard missing %s status=%d", want, status)
		}
	}
	status, body, _ = admin.request(http.MethodGet, "/audit?q="+url.QueryEscape("不存在的动作xyz"), nil)
	if status != http.StatusOK || !strings.Contains(body, "没有符合筛选的记录") {
		t.Fatalf("audit filter empty state status=%d", status)
	}
	status, body, _ = admin.request(http.MethodGet, "/webhooks", nil)
	if status != http.StatusOK || !strings.Contains(body, "还没有投递记录") {
		t.Fatalf("webhook empty state status=%d", status)
	}
	status, body, _ = admin.request(http.MethodGet, "/users", nil)
	if status != http.StatusOK || !strings.Contains(body, adminName) || strings.Contains(body, viewerPassword) || strings.Contains(body, adminPassword) {
		t.Fatalf("users page leaked a password or missed the admin: status=%d", status)
	}
	status, body, _ = admin.request(http.MethodGet, "/setup", nil)
	if status != http.StatusOK || !strings.Contains(body, "还没有主机") {
		t.Fatalf("setup empty state status=%d", status)
	}
	status, body, _ = admin.request(http.MethodGet, "/cluster", nil)
	if status != http.StatusOK || !strings.Contains(body, "还没有主机") {
		t.Fatalf("cluster empty state status=%d", status)
	}
	status, body, _ = admin.request(http.MethodGet, "/platform", nil)
	if status != http.StatusOK {
		t.Fatalf("platform status=%d", status)
	}

	longQuery := strings.Repeat("筛", 201)
	status, body, _ = admin.request(http.MethodGet, "/audit?q="+url.QueryEscape(longQuery), nil)
	if status != http.StatusBadRequest || !strings.Contains(body, "筛选条件无效") {
		t.Fatalf("audit filter status=%d", status)
	}

	csrf := admin.csrf("/hosts/new")
	status, _, final = admin.request(http.MethodPost, "/hosts/new", url.Values{
		"_csrf": {csrf}, "name": {" "}, "uri": {"qemu:///system"}, "enabled": {"1"},
	})
	if status != http.StatusOK || !strings.Contains(final, "%E4%B8%BB%E6%9C%BA%E5%90%8D%E7%A7%B0") {
		t.Fatalf("blank host name status=%d final=%s", status, final)
	}
	status, _, final = admin.request(http.MethodPost, "/hosts/new", url.Values{
		"_csrf": {csrf}, "name": {"tour-host"}, "uri": {"not a uri"}, "enabled": {"1"},
	})
	if status != http.StatusOK || !strings.Contains(final, "URI") {
		t.Fatalf("bad uri status=%d final=%s", status, final)
	}
	status, body, _ = admin.request(http.MethodGet, "/hosts", nil)
	if strings.Contains(body, "tour-host") {
		t.Fatal("invalid host form created a host")
	}

	csrf = admin.csrf("/users/new")
	status, _, final = admin.request(http.MethodPost, "/users/new", url.Values{
		"_csrf": {csrf}, "username": {"ab"}, "password": {"short-password"}, "role": {"viewer"},
	})
	if status != http.StatusOK || !strings.Contains(final, "%E7%94%A8%E6%88%B7%E5%90%8D") {
		t.Fatalf("short username status=%d final=%s", status, final)
	}
	status, _, final = admin.request(http.MethodPost, "/users/new", url.Values{
		"_csrf": {csrf}, "username": {"tour-user"}, "password": {"short"}, "role": {"viewer"},
	})
	if status != http.StatusOK || !strings.Contains(final, "%E5%AF%86%E7%A0%81") {
		t.Fatalf("short password status=%d final=%s", status, final)
	}
	status, _, final = admin.request(http.MethodPost, "/users/new", url.Values{
		"_csrf": {csrf}, "username": {"tour-user"}, "password": {"long-enough-password"}, "role": {"root"},
	})
	if status != http.StatusOK || !strings.Contains(final, "%E8%A7%92%E8%89%B2%E6%97%A0%E6%95%88") {
		t.Fatalf("bad role status=%d final=%s", status, final)
	}

	hostName := "tour-" + strings.ReplaceAll(id.New(""), "-", "")[:8]
	status, _, final = admin.request(http.MethodPost, "/hosts/new", url.Values{
		"_csrf": {admin.csrf("/hosts/new")}, "name": {hostName}, "uri": {"qemu:///system"}, "enabled": {"1"},
	})
	if status != http.StatusOK || !strings.Contains(final, "/hosts/") {
		t.Fatalf("create isolated host status=%d final=%s", status, final)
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
		t.Fatal("isolated host was not stored")
	}

	status, body, _ = viewer.request(http.MethodGet, "/hosts/"+host.ID+"/storage", nil)
	if status != http.StatusOK || !strings.Contains(body, "存储") {
		t.Fatalf("viewer storage status=%d", status)
	}
	if strings.Contains(body, `value="pool-delete"`) || strings.Contains(body, "定义存储池") {
		t.Fatal("viewer storage page offered a mutation")
	}
	status, body, _ = viewer.request(http.MethodGet, "/hosts/"+host.ID+"/networks", nil)
	if status != http.StatusOK || !strings.Contains(body, "网络") {
		t.Fatalf("viewer network status=%d", status)
	}
	if strings.Contains(body, `value="net-define"`) || strings.Contains(body, "创建网络") {
		t.Fatal("viewer network page offered a mutation")
	}
	status, body, _ = viewer.request(http.MethodGet, "/hosts/missing-host/vms/web-prod", nil)
	if status != http.StatusNotFound || !strings.Contains(body, "不存在") {
		t.Fatalf("missing host vm status=%d", status)
	}
	status, body, _ = viewer.request(http.MethodGet, "/hosts/"+host.ID+"/storage?pool=../default", nil)
	if status != http.StatusBadRequest || !strings.Contains(body, "存储池名称无效") {
		t.Fatalf("bad pool status=%d", status)
	}
	status, body, _ = admin.request(http.MethodGet, "/hosts/"+host.ID+"/networks", nil)
	if status != http.StatusOK || !strings.Contains(body, ">default<") || !strings.Contains(body, "还没有地址池") {
		t.Fatalf("network page status=%d default=%v pools=%v", status, strings.Contains(body, ">default<"), strings.Contains(body, "还没有地址池"))
	}
	status, _, final = admin.request(http.MethodPost, "/hosts/"+host.ID+"/networks/action", url.Values{
		"_csrf": {admin.csrf("/hosts/" + host.ID + "/networks")}, "action": {"net-define"}, "name": {"bad name"}, "mode": {"nat"}, "address": {"192.0.2.0"}, "prefix": {"24"},
	})
	if status != http.StatusOK || !strings.Contains(final, "%E5%90%8D%E7%A7%B0") && !strings.Contains(final, "%E5%8F%82%E6%95%B0") {
		t.Fatalf("bad network name status=%d final=%s", status, final)
	}
	status, body, _ = admin.request(http.MethodGet, "/hosts/"+host.ID+"/storage", nil)
	if status != http.StatusOK || !strings.Contains(body, "default") || strings.Contains(body, "还没有存储池") {
		t.Fatalf("storage page status=%d", status)
	}
}
