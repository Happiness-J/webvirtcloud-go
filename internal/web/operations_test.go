package web

import (
	"net/http"
	"net/http/httptest"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"webvirtcloud-go/internal/command"
	"webvirtcloud-go/internal/libvirt"
)

func TestParseCapacityBytes(t *testing.T) {
	got, err := parseCapacityBytes("80.00 GiB")
	if err != nil || got != 80<<30 {
		t.Fatalf("parseCapacityBytes(80 GiB) = %d, %v", got, err)
	}
	if _, err := parseCapacityBytes("80"); err == nil {
		t.Fatal("capacity without a unit was accepted")
	}
	if _, err := parseCapacityBytes("80 XB"); err == nil {
		t.Fatal("unknown capacity unit was accepted")
	}
}

func TestParseScaledAmount(t *testing.T) {
	tests := []struct {
		input string
		want  uint64
		ok    bool
	}{
		{input: "1K", want: 1 << 10, ok: true},
		{input: "10G", want: 10 << 30, ok: true},
		{input: "2T", want: 2 << 40, ok: true},
		{input: "", ok: false},
		{input: "0G", ok: false},
		{input: "-1G", ok: false},
		{input: "+1G", ok: false},
		{input: "1.5G", ok: false},
		{input: "1X", ok: false},
	}
	for _, tc := range tests {
		got, err := parseScaledAmount(tc.input)
		if (err == nil) != tc.ok || (tc.ok && got != tc.want) {
			t.Errorf("parseScaledAmount(%q) = %d, %v; want %d, ok=%v", tc.input, got, err, tc.want, tc.ok)
		}
	}
}

func TestFindDiskDeviceRejectsCDROMAndUnknownTarget(t *testing.T) {
	devices := []libvirt.BlockDevice{
		{Type: "file", Device: "disk", Target: "vda", Source: "/images/vm.qcow2"},
		{Type: "file", Device: "cdrom", Target: "sda", Source: "/images/install.iso"},
	}
	if disk, ok := findDiskDevice(devices, "vda"); !ok || disk.Source != "/images/vm.qcow2" {
		t.Fatalf("find vda = %#v, %v", disk, ok)
	}
	for _, target := range []string{"sda", "vdb"} {
		if _, ok := findDiskDevice(devices, target); ok {
			t.Errorf("findDiskDevice(%q) unexpectedly succeeded", target)
		}
	}
}

func TestValidVolumeFormat(t *testing.T) {
	for _, format := range []string{"raw", "qcow", "qcow2", "qed", "vmdk", "iso"} {
		if !validVolumeFormat(format) {
			t.Errorf("validVolumeFormat(%q) = false", format)
		}
	}
	if validVolumeFormat("parallels") {
		t.Fatal("validVolumeFormat accepted an untested format")
	}
}

func TestPoolIsActive(t *testing.T) {
	for _, state := range []string{"running", "Running", " active "} {
		if !poolIsActive(state) {
			t.Errorf("poolIsActive(%q) = false", state)
		}
	}
	for _, state := range []string{"", "inactive", "building", "degraded", "inaccessible", "unknown"} {
		if poolIsActive(state) {
			t.Errorf("poolIsActive(%q) = true", state)
		}
	}
}

func TestStorageDefineUsesNameField(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/hosts/host/storage/action", strings.NewReader("action=pool-define&name=nightly-pool&pool="))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if err := request.ParseForm(); err != nil {
		t.Fatal(err)
	}
	if request.Form.Get("action") != "pool-define" || request.Form.Get("name") == "" || request.Form.Get("pool") != "" {
		t.Fatal("pool creation form shape changed")
	}
}

func TestVolumeCreateOwnerFollowsProcess(t *testing.T) {
	owner, err := command.VolumeOwnerID()
	if err != nil {
		t.Fatal(err)
	}
	current, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	want, err := strconv.Atoi(current.Uid)
	if err != nil {
		t.Fatal(err)
	}
	if owner != want {
		t.Fatalf("volume owner = %d, want process uid %d", owner, want)
	}
	const group = 64055
	xmlText, err := command.VolumeXML("wvc-test-vol", "qcow2", 64<<20, 0o640, owner, group)
	if err != nil {
		t.Fatal(err)
	}
	if err := command.ValidateVolumeXML(xmlText, "wvc-test-vol", "qcow2", 64<<20, 0o640, owner, group); err != nil {
		t.Fatal(err)
	}
	if err := command.ValidateVolumeXML(xmlText, "wvc-test-vol", "qcow2", 64<<20, 0o640, 0, group); err == nil && owner != 0 {
		t.Fatal("volume XML still matches a hard-coded root owner")
	}
}

func TestVolumeMoveStagingPathStaysBesideSource(t *testing.T) {
	got, ok := volumeMoveStagingPath("/var/lib/libvirt/images/disk.qcow2", "moved")
	if !ok || got != "/var/lib/libvirt/images/.wvc-move-moved" {
		t.Fatalf("staging = %q ok=%v", got, ok)
	}
	if err := libvirt.ValidateName(filepath.Base(got)); err != nil {
		t.Fatalf("staging name cannot be deleted after a pool refresh: %v", err)
	}
	for _, path := range []string{"/disk.qcow2", "/var/lib/libvirt/images/disk.qcow2/", "/var/lib/../images/disk.qcow2"} {
		if _, ok := volumeMoveStagingPath(path, "moved"); ok {
			t.Fatalf("accepted staging path for %s", path)
		}
	}
}

func TestVolumeGrowFitsAvailablePoolSpace(t *testing.T) {
	available, err := parseCapacityBytes("25.63 MiB")
	if err != nil {
		t.Fatal(err)
	}
	grow, err := parseScaledAmount("64M")
	if err != nil {
		t.Fatal(err)
	}
	if grow <= available {
		t.Fatalf("64M grow = %d fits in %d available; the isolated pool did not", grow, available)
	}
	if got := volumeGrowExceedsAvailable(grow, available); !got {
		t.Fatal("volume grow was allowed past the pool available space")
	}
	if volumeGrowExceedsAvailable(8<<20, available) {
		t.Fatal("a grow inside the available space was refused")
	}
}
