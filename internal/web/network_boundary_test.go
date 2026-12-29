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

func TestNetworkIsolationBoundariesStayIsolated(t *testing.T) {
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
		SessionTTL: time.Hour, CommandTimeout: 30 * time.Second, MaxTimeout: time.Minute,
		MasterKeyFile: "unused", VirshBin: fakeVirsh, QemuImgBin: "wvc-missing-qemu-img",
		QemuIOBin: "wvc-missing-qemu-io", QemuNbdBin: "wvc-missing-qemu-nbd", MaxOutputBytes: 1024 * 1024,
		MaxArgs: 128, MaxStdinBytes: 1024 * 1024, Workers: 1, ConsoleTokenTTL: time.Minute,
		LoginWindow: time.Minute, LoginMaxFailures: 10, LoginGlobalMaxFailures: 50,
		ImageDir: t.TempDir(), VirtBins: map[string]string{"virt-xml": "wvc-missing-virt-xml"},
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
	operatorName := "op_" + strings.ReplaceAll(id.New(""), "-", "")[:8]
	viewerName := "view_" + strings.ReplaceAll(id.New(""), "-", "")[:8]
	adminPassword := "admin-network-password"
	operatorPassword := "operator-network-password"
	viewerPassword := "viewer-network-password"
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
	csrf := admin.csrf("/")
	hostName := id.New("host")
	status, _, final := admin.request(http.MethodPost, "/hosts/new", url.Values{
		"_csrf": {csrf}, "name": {hostName}, "uri": {"qemu:///system"}, "enabled": {"1"},
	})
	if status != http.StatusOK {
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
		t.Fatal("isolated host was not created")
	}
	otherName := hostName + "-other"
	status, _, final = admin.request(http.MethodPost, "/hosts/new", url.Values{
		"_csrf": {csrf}, "name": {otherName}, "uri": {"qemu:///system"}, "enabled": {"1"},
	})
	if status != http.StatusOK {
		t.Fatalf("create other host status=%d final=%s", status, final)
	}
	hosts, err = db.ListHosts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var other store.Host
	for _, item := range hosts {
		if item.Name == otherName {
			other = item
		}
	}
	if other.ID == "" || other.ID == host.ID {
		t.Fatal("second isolated host was not created")
	}
	operatorUser := updatedViewer(t, db, operatorName)
	if err := db.GrantHostAccess(ctx, operatorUser.ID, other.ID); err != nil {
		t.Fatal(err)
	}
	operator := loginTestUser(t, ts.URL, operatorName, operatorPassword)
	operatorCSRF := operator.csrf("/")
	networks := "/hosts/" + host.ID + "/networks/action"
	status, body, _ := operator.request(http.MethodPost, networks, url.Values{
		"_csrf": {operatorCSRF}, "action": {"net-define"}, "name": {"lab"}, "mode": {"isolated"},
		"address": {"192.0.2.0"}, "prefix": {"24"},
	})
	if status != http.StatusForbidden || strings.Contains(body, "192.0.2.1") {
		t.Fatalf("ungranted network define status=%d body=%s", status, body)
	}
	if jobs := jobCount(t, db, ctx); jobs != 0 {
		t.Fatalf("ungranted network define queued %d jobs", jobs)
	}
	if err := db.GrantHostAccess(ctx, operatorUser.ID, host.ID); err != nil {
		t.Fatal(err)
	}

	before := jobCount(t, db, ctx)
	status, body, final = operator.request(http.MethodPost, networks, url.Values{
		"_csrf": {operatorCSRF}, "action": {"net-define"}, "name": {"lab-net"}, "mode": {"nat"},
		"address": {"192.0.2.0"}, "prefix": {"24"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(body, "虚拟网络名称无效") || jobCount(t, db, ctx) != before {
		t.Fatalf("hyphenated network status=%d final=%s body=%s jobs=%d", status, final, body, jobCount(t, db, ctx))
	}
	status, body, final = operator.request(http.MethodPost, networks, url.Values{
		"_csrf": {operatorCSRF}, "action": {"net-define"}, "name": {"lab"}, "mode": {"nat"},
		"address": {"192.0.2.5"}, "prefix": {"24"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(body, "网络地址") || jobCount(t, db, ctx) != before {
		t.Fatalf("host address status=%d final=%s body=%s", status, final, body)
	}
	status, body, final = operator.request(http.MethodPost, networks, url.Values{
		"_csrf": {operatorCSRF}, "action": {"net-define"}, "name": {"lab"}, "mode": {"bridge"},
		"bridge": {"../br0"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(body, "桥接名称无效") || jobCount(t, db, ctx) != before {
		t.Fatalf("bad bridge status=%d final=%s body=%s", status, final, body)
	}
	status, body, final = operator.request(http.MethodPost, networks, url.Values{
		"_csrf": {operatorCSRF}, "action": {"net-define"}, "name": {"lab"}, "mode": {"route"},
		"address": {"192.0.2.0"}, "prefix": {"24"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(body, "网络模式无效") || jobCount(t, db, ctx) != before {
		t.Fatalf("forward mode status=%d final=%s body=%s", status, final, body)
	}
	status, body, final = operator.request(http.MethodPost, networks, url.Values{
		"_csrf": {operatorCSRF}, "action": {"net-define"}, "name": {"lab"}, "mode": {"nat"},
		"address": {"192.0.2.0"}, "prefix": {"24"}, "dhcp_start": {"192.0.2.1"}, "dhcp_end": {"192.0.2.20"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(body, "DHCP") || jobCount(t, db, ctx) != before {
		t.Fatalf("gateway dhcp status=%d final=%s body=%s", status, final, body)
	}
	status, body, final = operator.request(http.MethodPost, networks, url.Values{
		"_csrf": {operatorCSRF}, "action": {"net-define"}, "name": {"default"}, "mode": {"isolated"},
		"address": {"192.0.2.0"}, "prefix": {"24"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(body, "同名虚拟网络已经存在") || jobCount(t, db, ctx) != before {
		t.Fatalf("duplicate network status=%d final=%s body=%s jobs=%d", status, final, body, jobCount(t, db, ctx))
	}
	status, body, final = operator.request(http.MethodPost, networks, url.Values{
		"_csrf": {operatorCSRF}, "action": {"net-define"}, "name": {"lab"}, "mode": {"nat"},
		"address": {"192.168.122.0"}, "prefix": {"24"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(body, "重叠") || !strings.Contains(body, "default") || jobCount(t, db, ctx) != before {
		t.Fatalf("overlapping network status=%d final=%s body=%s jobs=%d", status, final, body, jobCount(t, db, ctx))
	}
	status, _, final = operator.request(http.MethodPost, networks, url.Values{
		"_csrf": {operatorCSRF}, "action": {"net-define"}, "name": {"lab"}, "mode": {"isolated"},
		"address": {"192.0.2.0"}, "prefix": {"24"},
	})
	if status != http.StatusOK || !strings.HasPrefix(final, "/jobs/job_") || jobCount(t, db, ctx) != before+1 {
		t.Fatalf("new isolated network status=%d final=%s jobs=%d", status, final, jobCount(t, db, ctx))
	}

	beforeDelete := jobCount(t, db, ctx)
	status, body, final = operator.request(http.MethodPost, networks, url.Values{
		"_csrf": {operatorCSRF}, "action": {"net-undefine"}, "network": {"../default"}, "confirm": {"yes"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || strings.Contains(final, "无法确认") || !strings.Contains(body, "虚拟网络名称无效") || jobCount(t, db, ctx) != beforeDelete {
		t.Fatalf("bad delete name status=%d final=%s body=%s jobs=%d", status, final, body, jobCount(t, db, ctx))
	}
	status, body, final = operator.request(http.MethodPost, networks, url.Values{
		"_csrf": {operatorCSRF}, "action": {"net-destroy"}, "network": {"default"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(body, "显式确认") || jobCount(t, db, ctx) != beforeDelete {
		t.Fatalf("unconfirmed destroy status=%d final=%s body=%s", status, final, body)
	}
	status, body, final = operator.request(http.MethodPost, networks, url.Values{
		"_csrf": {operatorCSRF}, "action": {"net-destroy"}, "network": {"default"}, "confirm": {"yes"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(body, "仍被") || jobCount(t, db, ctx) != beforeDelete {
		t.Fatalf("in-use destroy status=%d final=%s body=%s", status, final, body)
	}
	status, body, final = operator.request(http.MethodPost, networks, url.Values{
		"_csrf": {operatorCSRF}, "action": {"net-undefine"}, "network": {"default"}, "confirm": {"yes"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(body, "仍被") || jobCount(t, db, ctx) != beforeDelete {
		t.Fatalf("in-use undefine status=%d final=%s body=%s", status, final, body)
	}
	status, body, final = operator.request(http.MethodPost, networks, url.Values{
		"_csrf": {operatorCSRF}, "action": {"net-undefine"}, "network": {"missingnet"}, "confirm": {"yes"},
	})
	if status != http.StatusNotFound || strings.HasPrefix(final, "/jobs/") || !strings.Contains(body, "虚拟网络不存在") || jobCount(t, db, ctx) != beforeDelete {
		t.Fatalf("missing undefine status=%d final=%s body=%s jobs=%d", status, final, body, jobCount(t, db, ctx))
	}
	status, body, final = operator.request(http.MethodPost, networks, url.Values{
		"_csrf": {operatorCSRF}, "action": {"net-port-create"}, "network": {"default"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(body, "未知网络操作") || jobCount(t, db, ctx) != beforeDelete {
		t.Fatalf("port forward status=%d final=%s body=%s", status, final, body)
	}
	status, body, final = operator.request(http.MethodPost, networks, url.Values{
		"_csrf": {operatorCSRF}, "action": {"net-dhcp-range"}, "network": {"default"}, "phase": {"add"},
		"address": {"192.0.2.0"}, "prefix": {"24"}, "current_start": {"192.0.2.10"}, "current_end": {"192.0.2.50"},
		"dhcp_start": {"198.51.100.20"}, "dhcp_end": {"198.51.100.80"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(body, "DHCP") || jobCount(t, db, ctx) != beforeDelete {
		t.Fatalf("outside dhcp status=%d final=%s body=%s", status, final, body)
	}

	vmAction := "/hosts/" + host.ID + "/vms/web-prod/action"
	beforeFirewall := jobCount(t, db, ctx)
	status, body, final = operator.request(http.MethodPost, vmAction, url.Values{
		"_csrf": {operatorCSRF}, "action": {"firewall-apply"}, "snapshot": {"not-a-mac"}, "antispoof": {"yes"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(body, "网卡") || jobCount(t, db, ctx) != beforeFirewall {
		t.Fatalf("bad firewall mac status=%d final=%s body=%s", status, final, body)
	}
	status, _, final = operator.request(http.MethodPost, vmAction, url.Values{
		"_csrf": {operatorCSRF}, "action": {"firewall-apply"}, "snapshot": {"52:54:00:00:00:01"}, "antispoof": {"yes"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || jobCount(t, db, ctx) != beforeFirewall {
		t.Fatalf("running firewall status=%d final=%s jobs=%d", status, final, jobCount(t, db, ctx))
	}

	viewer := loginTestUser(t, ts.URL, viewerName, viewerPassword)
	viewerCSRF := viewer.csrf("/")
	status, body, _ = viewer.request(http.MethodPost, networks, url.Values{
		"_csrf": {viewerCSRF}, "action": {"net-define"}, "name": {"lab"}, "mode": {"isolated"},
		"address": {"192.0.2.0"}, "prefix": {"24"},
	})
	if status != http.StatusForbidden {
		t.Fatalf("viewer network define status=%d body=%s", status, body)
	}
	status, body, _ = viewer.request(http.MethodPost, vmAction, url.Values{
		"_csrf": {viewerCSRF}, "action": {"firewall-apply"}, "snapshot": {"52:54:00:00:00:01"},
	})
	if status != http.StatusForbidden {
		t.Fatalf("viewer firewall status=%d body=%s", status, body)
	}
	if jobs := jobCount(t, db, ctx); jobs != beforeFirewall {
		t.Fatalf("rejected network boundaries queued jobs: before=%d after=%d", beforeFirewall, jobs)
	}
}
