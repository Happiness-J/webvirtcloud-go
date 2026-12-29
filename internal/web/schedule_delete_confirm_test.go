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

func TestScheduleDeleteRequiresConfirm(t *testing.T) {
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
		SessionTTL: time.Hour, CommandTimeout: 30 * time.Second, MaxTimeout: time.Hour,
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

	name := "sched_" + strings.ReplaceAll(id.New(""), "-", "")[:8]
	password := "schedule-delete-password"
	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.CreateUser(ctx, store.User{ID: id.New("user"), Username: name, PasswordHash: hash, Role: "admin"}); err != nil {
		t.Fatal(err)
	}
	client := loginTestUser(t, ts.URL, name, password)
	csrf := client.csrf("/")
	hostName := id.New("host")
	status, _, final := client.request(http.MethodPost, "/hosts/new", url.Values{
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
		t.Fatal("host missing")
	}
	vm := "web-prod"
	status, body, _ := client.request(http.MethodPost, "/hosts/"+host.ID+"/vms/"+vm+"/schedule", url.Values{
		"_csrf": {csrf}, "kind": {"snapshot"}, "interval_hours": {"6"}, "retain_count": {"2"},
	})
	if status != http.StatusOK || !strings.Contains(body, "定时任务已保存") {
		t.Fatalf("save schedule status=%d", status)
	}
	status, body, _ = client.request(http.MethodPost, "/hosts/"+host.ID+"/vms/"+vm+"/schedule/delete", url.Values{
		"_csrf": {csrf}, "kind": {"snapshot"},
	})
	if status != http.StatusOK || !strings.Contains(body, "删除定时任务需要确认") {
		t.Fatalf("unconfirmed delete status=%d body has message=%v", status, strings.Contains(body, "删除定时任务需要确认"))
	}
	left, err := db.ListVMSchedules(ctx, host.ID, vm)
	if err != nil {
		t.Fatal(err)
	}
	if len(left) != 1 || left[0].Kind != "snapshot" {
		t.Fatalf("schedule removed without confirm: %+v", left)
	}
	status, body, _ = client.request(http.MethodPost, "/hosts/"+host.ID+"/vms/"+vm+"/schedule/delete", url.Values{
		"_csrf": {csrf}, "kind": {"snapshot"}, "confirm": {"yes"},
	})
	if status != http.StatusOK || !strings.Contains(body, "定时任务已删除") {
		t.Fatalf("confirmed delete status=%d", status)
	}
	left, err = db.ListVMSchedules(ctx, host.ID, vm)
	if err != nil {
		t.Fatal(err)
	}
	if len(left) != 0 {
		t.Fatalf("confirmed delete left schedules: %+v", left)
	}
}
