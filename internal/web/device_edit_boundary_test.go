package web

import (
	"context"
	"encoding/json"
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

func TestVMDeviceEditBoundariesStayIsolated(t *testing.T) {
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
	fakeQemuImg, err := filepath.Abs("../../testdata/fake-qemu-img")
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		SessionTTL: time.Hour, CommandTimeout: 30 * time.Second, MaxTimeout: time.Minute,
		MasterKeyFile: "unused", VirshBin: fakeVirsh, QemuImgBin: fakeQemuImg,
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
	operatorName := "op_" + strings.ReplaceAll(id.New(""), "-", "")[:8]
	desktopName := "desk_" + strings.ReplaceAll(id.New(""), "-", "")[:8]
	viewerName := "view_" + strings.ReplaceAll(id.New(""), "-", "")[:8]
	adminPassword := "admin-device-password"
	operatorPassword := "operator-device-password"
	desktopPassword := "desktop-device-password"
	viewerPassword := "viewer-device-password"
	for _, user := range []struct{ name, password, role string }{
		{adminName, adminPassword, "admin"},
		{operatorName, operatorPassword, "operator"},
		{desktopName, desktopPassword, "desktop"},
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
	desktopUser := updatedViewer(t, db, desktopName)
	if err := db.GrantHostAccess(ctx, operatorUser.ID, other.ID); err != nil {
		t.Fatal(err)
	}
	if err := db.GrantVMAccess(ctx, desktopUser.ID, host.ID, "web-prod"); err != nil {
		t.Fatal(err)
	}
	operator := loginTestUser(t, ts.URL, operatorName, operatorPassword)
	operatorCSRF := operator.csrf("/")
	action := "/hosts/" + host.ID + "/vms/web-prod/action"
	resource := "/hosts/" + host.ID + "/vms/web-prod/resource"
	resize := "/hosts/" + host.ID + "/vms/web-prod/disk-resize"

	before := jobCount(t, db, ctx)
	status, body, _ := operator.request(http.MethodPost, action, url.Values{
		"_csrf": {operatorCSRF}, "action": {"disk-attach"}, "snapshot": {"/var/lib/libvirt/images/data.qcow2"},
	})
	if status != http.StatusForbidden || jobCount(t, db, ctx) != before {
		t.Fatalf("ungranted disk attach status=%d jobs=%d body=%s", status, jobCount(t, db, ctx), body)
	}
	if err := db.GrantHostAccess(ctx, operatorUser.ID, host.ID); err != nil {
		t.Fatal(err)
	}

	reject := func(name, path string, form url.Values, want string) {
		t.Helper()
		count := jobCount(t, db, ctx)
		status, body, final := operator.request(http.MethodPost, path, form)
		if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(body, want) || jobCount(t, db, ctx) != count {
			t.Fatalf("%s status=%d final=%s jobs=%d body=%s", name, status, final, jobCount(t, db, ctx), body)
		}
	}
	reject("bad disk path", action, url.Values{
		"_csrf": {operatorCSRF}, "action": {"disk-attach"}, "snapshot": {"/var/lib/libvirt/images/../secret.qcow2"},
	}, "热添加磁盘")
	reject("boot disk detach", action, url.Values{
		"_csrf": {operatorCSRF}, "action": {"disk-detach"}, "snapshot": {"vda"}, "confirm": {"yes"},
	}, "只能热卸载 virtio 数据盘")
	reject("live user nic", action, url.Values{
		"_csrf": {operatorCSRF}, "action": {"nic-attach"}, "network": {"user"},
	}, "用户态网卡不能热添加")
	reject("bad nic mac", action, url.Values{
		"_csrf": {operatorCSRF}, "action": {"nic-detach"}, "kind": {"network"}, "mac": {"not-a-mac"}, "confirm": {"yes"},
	}, "MAC")
	reject("bad iso", action, url.Values{
		"_csrf": {operatorCSRF}, "action": {"cdrom-change"}, "snapshot": {"sda"}, "media": {"/iso/tools.bin"},
	}, "光盘")
	reject("cpu above cap", resource, url.Values{
		"_csrf": {operatorCSRF}, "kind": {"cpu"}, "scope": {"live"}, "cpu_count": {"256"},
	}, "超过最大上限")
	reject("cpu max while running", resource, url.Values{
		"_csrf": {operatorCSRF}, "kind": {"cpu-max"}, "cpu_count": {"8"},
	}, "关机")
	reject("memory above cap", resource, url.Values{
		"_csrf": {operatorCSRF}, "kind": {"memory"}, "scope": {"live"}, "memory_amount": {"8G"},
	}, "超过最大内存")
	reject("memory max while running", resource, url.Values{
		"_csrf": {operatorCSRF}, "kind": {"memory-max"}, "memory_amount": {"8G"},
	}, "关机")
	reject("bad memory amount", resource, url.Values{
		"_csrf": {operatorCSRF}, "kind": {"memory"}, "scope": {"config"}, "memory_amount": {"4X"},
	}, "内存容量格式无效")
	reject("video while running", action, url.Values{
		"_csrf": {operatorCSRF}, "action": {"video-model"}, "video_model": {"qxl"}, "video_vram": {"64"},
	}, "关机")
	reject("bad video vram", action, url.Values{
		"_csrf": {operatorCSRF}, "action": {"video-model"}, "video_model": {"qxl"}, "video_vram": {"15"},
	}, "显存")
	reject("shrink while running", resize, url.Values{
		"_csrf": {operatorCSRF}, "disk_target": {"vda"}, "disk_mode": {"shrink"}, "disk_amount": {"1G"}, "confirm_text": {"SHRINK"},
	}, "关机")
	reject("bad resize amount", resize, url.Values{
		"_csrf": {operatorCSRF}, "disk_target": {"vda"}, "disk_mode": {"grow"}, "disk_amount": {"10X"},
	}, "容量调整值无效")

	accept := func(name, path string, form url.Values, wantTool string, wantArgs ...string) {
		t.Helper()
		status, body, final := operator.request(http.MethodPost, path, form)
		if status != http.StatusOK || !strings.HasPrefix(final, "/jobs/job_") {
			t.Fatalf("%s status=%d final=%s body=%s", name, status, final, body)
		}
		jobID := strings.TrimPrefix(strings.Split(final, "?")[0], "/jobs/")
		job, err := db.GetJob(ctx, jobID)
		if err != nil {
			t.Fatal(err)
		}
		var args []string
		if err := json.Unmarshal([]byte(job.ArgsJSON), &args); err != nil {
			t.Fatal(err)
		}
		if job.Tool != wantTool {
			t.Fatalf("%s tool=%s args=%v", name, job.Tool, args)
		}
		if len(args) < len(wantArgs) {
			t.Fatalf("%s args=%v want prefix %v", name, args, wantArgs)
		}
		for i, want := range wantArgs {
			if args[i] != want {
				t.Fatalf("%s args=%v want prefix %v", name, args, wantArgs)
			}
		}
		if _, err := command.JobMinimumRole(job.Kind, job.Tool, args); err != nil {
			t.Fatalf("%s queued args rejected by policy: %v args=%v", name, err, args)
		}
	}
	accept("hot disk", action, url.Values{
		"_csrf": {operatorCSRF}, "action": {"disk-attach"}, "snapshot": {"/var/lib/libvirt/images/data.qcow2"},
	}, "virsh", "attach-disk", "web-prod", "/var/lib/libvirt/images/data.qcow2", "vdb", "--targetbus", "virtio", "--subdriver", "qcow2", "--live", "--config")
	accept("hot nic", action, url.Values{
		"_csrf": {operatorCSRF}, "action": {"nic-attach"}, "network": {"default"},
	}, "virsh", "attach-interface", "web-prod", "network", "default", "--model", "virtio", "--live", "--config")
	accept("cpu live", resource, url.Values{
		"_csrf": {operatorCSRF}, "kind": {"cpu"}, "scope": {"live"}, "cpu_count": {"2"},
	}, "virsh", "setvcpus", "web-prod", "2", "--live", "--config")
	accept("memory config", resource, url.Values{
		"_csrf": {operatorCSRF}, "kind": {"memory"}, "scope": {"config"}, "memory_amount": {"2G"},
	}, "virsh", "setmem", "web-prod", "2097152", "--config")
	accept("disk grow", resize, url.Values{
		"_csrf": {operatorCSRF}, "disk_target": {"vda"}, "disk_mode": {"grow"}, "disk_amount": {"1G"},
	}, "virsh", "blockresize", "web-prod", "vda")

	marker := filepath.Join(os.TempDir(), "wvc-fake-virsh-"+host.ID+"-web-prod")
	if err := os.WriteFile(marker, []byte("shut off\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Remove(marker) })
	reject("disk attach while off", action, url.Values{
		"_csrf": {operatorCSRF}, "action": {"disk-attach"}, "snapshot": {"/var/lib/libvirt/images/data.qcow2"},
	}, "热插拔只适用于正在运行的虚拟机")
	reject("live cpu while off", resource, url.Values{
		"_csrf": {operatorCSRF}, "kind": {"cpu"}, "scope": {"live"}, "cpu_count": {"2"},
	}, "在线资源调整要求虚拟机正在运行")
	accept("cpu max while off", resource, url.Values{
		"_csrf": {operatorCSRF}, "kind": {"cpu-max"}, "cpu_count": {"8"},
	}, "virsh", "setvcpus", "web-prod", "8", "--maximum", "--config")
	accept("memory max while off", resource, url.Values{
		"_csrf": {operatorCSRF}, "kind": {"memory-max"}, "memory_amount": {"6G"},
	}, "virsh", "setmaxmem", "web-prod")
	accept("offline nic", action, url.Values{
		"_csrf": {operatorCSRF}, "action": {"nic-attach"}, "network": {"default"},
	}, "virsh", "attach-device", "web-prod", "/dev/stdin", "--config")
	videoCount := jobCount(t, db, ctx)
	status, body, final = operator.request(http.MethodPost, action, url.Values{
		"_csrf": {operatorCSRF}, "action": {"video-model"}, "video_model": {"qxl"}, "video_vram": {"64"},
	})
	if strings.HasPrefix(final, "/jobs/job_") {
		accept("video while off", action, url.Values{
			"_csrf": {operatorCSRF}, "action": {"video-model"}, "video_model": {"qxl"}, "video_vram": {"64"},
		}, "virt-xml", "web-prod", "--edit", "--video", "model=qxl,vram=65536")
	} else if status != http.StatusOK || !strings.Contains(body, "未安装工具 virt-xml") || jobCount(t, db, ctx) != videoCount {
		t.Fatalf("video while off status=%d final=%s jobs=%d body=%s", status, final, jobCount(t, db, ctx), body)
	}
	accept("offline shrink", resize, url.Values{
		"_csrf": {operatorCSRF}, "disk_target": {"vda"}, "disk_mode": {"shrink"}, "disk_amount": {"1G"}, "confirm_text": {"SHRINK"},
	}, "qemu-img", "resize", "--shrink")

	desktop := loginTestUser(t, ts.URL, desktopName, desktopPassword)
	desktopCSRF := desktop.csrf("/")
	count := jobCount(t, db, ctx)
	status, body, _ = desktop.request(http.MethodPost, action, url.Values{
		"_csrf": {desktopCSRF}, "action": {"disk-attach"}, "snapshot": {"/var/lib/libvirt/images/data.qcow2"},
	})
	if status != http.StatusOK || !strings.Contains(body, "桌面用户只能启动或正常关闭") || jobCount(t, db, ctx) != count {
		t.Fatalf("desktop disk attach status=%d jobs=%d body=%s", status, jobCount(t, db, ctx), body)
	}
	status, _, _ = desktop.request(http.MethodPost, resource, url.Values{
		"_csrf": {desktopCSRF}, "kind": {"cpu"}, "scope": {"config"}, "cpu_count": {"2"},
	})
	if status != http.StatusForbidden || jobCount(t, db, ctx) != count {
		t.Fatalf("desktop resource status=%d jobs=%d", status, jobCount(t, db, ctx))
	}
	viewer := loginTestUser(t, ts.URL, viewerName, viewerPassword)
	viewerCSRF := viewer.csrf("/")
	status, _, _ = viewer.request(http.MethodPost, resize, url.Values{
		"_csrf": {viewerCSRF}, "disk_target": {"vda"}, "disk_mode": {"grow"}, "disk_amount": {"1G"},
	})
	if status != http.StatusForbidden || jobCount(t, db, ctx) != count {
		t.Fatalf("viewer resize status=%d jobs=%d", status, jobCount(t, db, ctx))
	}
	status, body, _ = viewer.request(http.MethodGet, "/hosts/"+host.ID+"/vms/web-prod", nil)
	if status != http.StatusOK || strings.Contains(body, "热添加磁盘") || strings.Contains(body, "提交内存调整") {
		t.Fatalf("viewer detail leaked device editors status=%d", status)
	}
}
