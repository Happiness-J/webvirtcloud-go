package web

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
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

func TestRecentJobsAPIScopesAndOrders(t *testing.T) {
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
	cfg := config.Config{
		SessionTTL: time.Hour, CommandTimeout: 5 * time.Second, MaxTimeout: time.Minute,
		MasterKeyFile: "unused", VirshBin: "wvc-missing-virsh", QemuImgBin: "wvc-missing-qemu-img",
		QemuIOBin: "wvc-missing-qemu-io", QemuNbdBin: "wvc-missing-qemu-nbd", MaxOutputBytes: 1024,
		MaxArgs: 8, MaxStdinBytes: 1024, Workers: 1, ConsoleTokenTTL: time.Minute,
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
	password := "recent-job-password"
	names := map[string]string{"viewer": "recent_view_" + suffix, "operator": "recent_other_" + suffix, "admin": "recent_admin_" + suffix}
	users := map[string]store.User{}
	for role, name := range names {
		hash, hashErr := auth.HashPassword(password)
		if hashErr != nil {
			t.Fatal(hashErr)
		}
		user := store.User{ID: id.New("user"), Username: name, PasswordHash: hash, Role: role}
		if err := db.CreateUser(ctx, user); err != nil {
			t.Fatal(err)
		}
		users[role] = user
	}
	hostID := id.New("host")
	sealed, err := cipher.SealFor("host:"+hostID, "qemu:///system")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.CreateHost(ctx, store.Host{ID: hostID, Name: "recent-host", URICiphertext: sealed, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	seed := func(user store.User, label, final string) string {
		jobID := id.New("job")
		if err := db.EnqueueJob(ctx, store.Job{
			ID: jobID, UserID: user.ID, HostID: hostID, Kind: "vm-action", Label: label,
			Tool: "virsh", ArgsJSON: `["dominfo","` + label + `"]`, TimeoutSeconds: 30, ReadOnly: true,
		}); err != nil {
			t.Fatal(err)
		}
		if final == "queued" {
			return jobID
		}
		claimed, err := db.ClaimJob(ctx, "recent-"+label)
		if err != nil || claimed == nil || claimed.ID != jobID {
			t.Fatalf("claim %s = %#v %v", label, claimed, err)
		}
		if final == "running" {
			return jobID
		}
		if ok, err := db.FinishJob(ctx, jobID, "recent-"+label, final, "", ""); err != nil || !ok {
			t.Fatalf("finish %s = %v %v", label, ok, err)
		}
		return jobID
	}
	failedID := seed(users["viewer"], "failed-job", "failed")
	okID := seed(users["viewer"], "ok-job", "succeeded")
	runningID := seed(users["viewer"], "running-job", "running")
	otherID := seed(users["operator"], "other-job", "running")
	queuedID := seed(users["viewer"], "queued-job", "queued")
	time.Sleep(20 * time.Millisecond)

	anon := newTestClient(t, ts.URL)
	status, body, _ := anon.request(http.MethodGet, "/api/v1/jobs/recent", nil)
	if status != http.StatusUnauthorized || !strings.Contains(body, "authentication_required") {
		t.Fatalf("anonymous status=%d body=%s", status, body)
	}
	viewer := loginTestUser(t, ts.URL, names["viewer"], password)
	status, body, _ = viewer.request(http.MethodGet, "/api/v1/jobs/recent", nil)
	if status != http.StatusOK {
		t.Fatalf("viewer status=%d body=%s", status, body)
	}
	var payload struct {
		Jobs []struct {
			ID string `json:"id"`
		} `json:"jobs"`
		Active  int `json:"active"`
		Running int `json:"running"`
		Queued  int `json:"queued"`
	}
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, job := range payload.Jobs {
		ids = append(ids, job.ID)
	}
	want := []string{runningID, queuedID, okID, failedID}
	if strings.Join(ids, ",") != strings.Join(want, ",") || payload.Running != 1 || payload.Queued != 1 || payload.Active != 2 {
		t.Fatalf("viewer payload ids=%v counts=%d/%d/%d", ids, payload.Running, payload.Queued, payload.Active)
	}
	if strings.Contains(body, otherID) {
		t.Fatalf("viewer saw another user's job: %s", body)
	}
	admin := loginTestUser(t, ts.URL, names["admin"], password)
	status, body, _ = admin.request(http.MethodGet, "/api/v1/jobs/recent", nil)
	if status != http.StatusOK || !strings.Contains(body, otherID) || !strings.Contains(body, runningID) {
		t.Fatalf("admin status=%d body=%s", status, body)
	}
}
