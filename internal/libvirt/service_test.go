package libvirt

import (
	"context"
	"encoding/xml"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"webvirtcloud-go/internal/command"
	"webvirtcloud-go/internal/config"
	"webvirtcloud-go/internal/secret"
	"webvirtcloud-go/internal/store"
)

func TestCanonicalHostStatsReadsLocalizedNodeInfo(t *testing.T) {
	got := canonicalHostStats(ParseKeyValue("CPU 型号：        x86_64\nCPU：               8\nCPU 频率：        1800 MHz\nCPU socket：        1\n每个 socket 的内核数： 8\n每个内核的线程数： 1\nNUMA 单元：       1\n内存大小：      64307964 KiB\n"))
	if got["CPU model"] != "x86_64" || got["CPU(s)"] != "8" || got["CPU frequency"] != "1800 MHz" || got["CPU socket(s)"] != "1" || got["Core(s) per socket"] != "8" || got["Thread(s) per core"] != "1" || got["NUMA cell(s)"] != "1" || got["Memory size"] != "64307964 KiB" {
		t.Fatalf("localized nodeinfo = %#v", got)
	}
	english := canonicalHostStats(ParseKeyValue("CPU model:           x86_64\nCPU(s):              8\nMemory size:         64307964 KiB\n"))
	if english["CPU model"] != "x86_64" || english["CPU(s)"] != "8" || english["Memory size"] != "64307964 KiB" {
		t.Fatalf("english nodeinfo = %#v", english)
	}
}

func TestCanonicalHostStatsReadsLocalizedCPU(t *testing.T) {
	got := canonicalHostStats(ParseKeyValue("用法：        29.3%\n用户：        24.4%\n系统：         4.9%\n闲置：        69.1%\niowait:           0.9%\n客户机：      0.8%\n"))
	if got["usage"] != "29.3%" || got["user"] != "24.4%" || got["system"] != "4.9%" || got["idle"] != "69.1%" || got["iowait"] != "0.9%" || got["guest"] != "0.8%" {
		t.Fatalf("localized cpu = %#v", got)
	}
}

func TestCanonicalBlockInfoKeepsLocalizedCapacity(t *testing.T) {
	got := canonicalBlockInfo(ParseKeyValue("容量：       1099511627776\n分配：       26906820608\n物理：       1099679662080\n"))
	if got["Capacity"] != "1099511627776" || got["Allocation"] != "26906820608" || got["Physical"] != "1099679662080" {
		t.Fatalf("localized block info = %#v", got)
	}
	capacity, err := strconv.ParseUint(strings.TrimSpace(got["Capacity"]), 10, 64)
	if err != nil || capacity != 1099511627776 {
		t.Fatalf("capacity = %d %v", capacity, err)
	}
	english := canonicalBlockInfo(ParseKeyValue("Capacity:       1099511627776\nAllocation:     26906820608\nPhysical:       1099679662080\n"))
	if english["Capacity"] != "1099511627776" || english["Allocation"] != "26906820608" || english["Physical"] != "1099679662080" {
		t.Fatalf("english block info changed: %#v", english)
	}
}

func TestParseTableDomains(t *testing.T) {
	output := ` Id   Name         State
------------------------------
 7    web-prod     running
 -    db-test      shut off
`
	rows := ParseTable(output)
	if len(rows) != 2 || rows[0][1] != "web-prod" || rows[1][1] != "db-test" {
		t.Fatalf("unexpected rows: %#v", rows)
	}
}

func TestParseKeyValue(t *testing.T) {
	got := ParseKeyValue("Id:             7\nState:          running\nCPU(s):         4\n")
	if got["Id"] != "7" || got["State"] != "running" || got["CPU(s)"] != "4" {
		t.Fatalf("unexpected map: %#v", got)
	}
}

func TestCanonicalVolumeInfoKeepsLocalizedSize(t *testing.T) {
	raw := "名称：       disk.qcow2\n类型：       文件\n容量：       64.00 MiB\n分配：       196.00 KiB\n"
	got := canonicalVolumeInfo(ParseKeyValue(raw))
	if got["Name"] != "disk.qcow2" || got["Type"] != "file" {
		t.Fatalf("identity = %#v", got)
	}
	block := canonicalVolumeInfo(ParseKeyValue("类型：       块\n"))
	if block["Type"] != "block" {
		t.Fatalf("localized block type = %#v", block)
	}
	if got["Capacity"] != "64.00 MiB" || got["Allocation"] != "196.00 KiB" {
		t.Fatalf("localized sizes = %#v", got)
	}
	if readableCapacity(got["Capacity"]) != "64.0 MiB" || readableCapacity(got["Allocation"]) != "196.0 KiB" {
		t.Fatalf("readable sizes = %q %q", readableCapacity(got["Capacity"]), readableCapacity(got["Allocation"]))
	}
	english := canonicalVolumeInfo(ParseKeyValue("Name:           disk.qcow2\nType:           file\nCapacity:       64.00 MiB\nAllocation:     196.00 KiB\n"))
	if english["Type"] != "file" || english["Capacity"] != "64.00 MiB" || english["Allocation"] != "196.00 KiB" {
		t.Fatalf("english volume info changed: %#v", english)
	}
}

func TestParseTablePreservesSpacesInsideColumns(t *testing.T) {
	output := ` Name                 Path
--------------------------------------------------------------
 disk image.img       /var/lib/libvirt/images/my  disk image.img
`
	rows := ParseTable(output)
	if len(rows) != 1 || len(rows[0]) != 2 {
		t.Fatalf("unexpected rows: %#v", rows)
	}
	if rows[0][0] != "disk image.img" || rows[0][1] != "/var/lib/libvirt/images/my  disk image.img" {
		t.Fatalf("unexpected row: %#v", rows[0])
	}
}

func TestParseTablePreservesSnapshotColumns(t *testing.T) {
	output := ` Name                 Creation Time               State
-----------------------------------------------------------------
 before upgrade       2026-10-31 12:34:56 +0800   shut off
 disk  checkpoint     2026-11-01 01:02:03 +0800   running
`
	rows := ParseTable(output)
	if len(rows) != 2 {
		t.Fatalf("unexpected rows: %#v", rows)
	}
	if rows[0][0] != "before upgrade" || rows[0][1] != "2026-10-31 12:34:56 +0800" || rows[0][2] != "shut off" {
		t.Fatalf("unexpected first row: %#v", rows[0])
	}
	if rows[1][0] != "disk  checkpoint" || rows[1][1] != "2026-11-01 01:02:03 +0800" || rows[1][2] != "running" {
		t.Fatalf("unexpected second row: %#v", rows[1])
	}
}

func TestParseTableKeepsWideSnapshotNames(t *testing.T) {
	output := " Name       Creation Time               State     Parent\n" +
		"-----------------------------------------------------------\n" +
		" 子快照乙   2026-12-25 02:57:45 +0800   shutoff   空格 名\n" +
		" 空格 名    2026-12-25 02:55:09 +0800   shutoff   \n"
	rows := ParseTable(output)
	if len(rows) != 2 {
		t.Fatalf("rows = %#v", rows)
	}
	if rows[0][0] != "子快照乙" || rows[0][2] != "shutoff" || rows[0][3] != "空格 名" {
		t.Fatalf("wide child = %#v", rows[0])
	}
	if rows[1][0] != "空格 名" || rows[1][2] != "shutoff" || strings.TrimSpace(rows[1][3]) != "" {
		t.Fatalf("wide root = %#v", rows[1])
	}
}

func TestCanonicalNetworkInfoKeepsLocalizedActiveNetwork(t *testing.T) {
	raw := `名称:       muse-nat
UUID:           05b195a1-14b7-47b8-87cd-01b7a2bc532f
活跃:       是
持久:       是
自动启动: 是
桥接:       virbr-muse
`
	got := canonicalNetworkInfo(ParseKeyValue(raw))
	if got["Active"] != "yes" || got["Persistent"] != "yes" || got["Autostart"] != "yes" {
		t.Fatalf("localized flags = %#v", got)
	}
	if got["Name"] != "muse-nat" || got["Bridge"] != "virbr-muse" || got["UUID"] == "" {
		t.Fatalf("identity = %#v", got)
	}
	inactive := canonicalNetworkInfo(ParseKeyValue("活跃:       否\n持久:       是\n"))
	if inactive["Active"] != "no" || inactive["Persistent"] != "yes" {
		t.Fatalf("inactive network = %#v", inactive)
	}
	english := canonicalNetworkInfo(ParseKeyValue("Active:         yes\nPersistent:     yes\nAutostart:      yes\nBridge:         virbr0\n"))
	if english["Active"] != "yes" || english["Persistent"] != "yes" || english["Autostart"] != "yes" || english["Bridge"] != "virbr0" {
		t.Fatalf("english network info changed: %#v", english)
	}
}

func TestCanonicalPoolInfoKeepsLocalizedActivePool(t *testing.T) {
	raw := `名称:       images
UUID:           1585ed4d-805a-44d2-a783-2d70c54941e3
状态:       运行
持久:       是
自动启动: 是
容量:       1.79 TiB
分配:       418.41 GiB
可用:       1.38 TiB
`
	got := canonicalPoolInfo(ParseKeyValue(raw))
	if got["State"] != "running" || got["Persistent"] != "yes" || got["Autostart"] != "yes" {
		t.Fatalf("localized flags = %#v", got)
	}
	if got["Capacity"] != "1.79 TiB" || got["Allocation"] != "418.41 GiB" || got["Available"] != "1.38 TiB" {
		t.Fatalf("localized sizes = %#v", got)
	}
	if got["Name"] != "images" || got["UUID"] == "" {
		t.Fatalf("identity = %#v", got)
	}
	english := canonicalPoolInfo(ParseKeyValue("State:          running\nAvailable:      1.38 TiB\n"))
	if english["State"] != "running" || english["Available"] != "1.38 TiB" {
		t.Fatalf("english pool info changed: %#v", english)
	}
	inactive := canonicalPoolInfo(ParseKeyValue("状态:       不活跃\n可用:       0 B\n"))
	if inactive["State"] != "inactive" || inactive["Available"] != "0 B" {
		t.Fatalf("inactive pool = %#v", inactive)
	}
}

func TestParseTableKeepsLocalizedVolumeColumns(t *testing.T) {
	output := " 名称   路径\n" +
		"--------------------------------------\n" +
		" src    /var/tmp/wvc-rt-vol-1224/src\n"
	rows := ParseTable(output)
	if len(rows) != 1 {
		t.Fatalf("rows = %#v", rows)
	}
	if rows[0][0] != "src" || rows[0][1] != "/var/tmp/wvc-rt-vol-1224/src" {
		t.Fatalf("volume row = %#v", rows[0])
	}
}

func TestParseMaxVCPUs(t *testing.T) {
	tests := []struct {
		name   string
		output string
		want   int
	}{
		{name: "bare number", output: "4\n", want: 4},
		{name: "table", output: "maximum      config         4\ncurrent      config         2\n", want: 4},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseMaxVCPUs(tc.output)
			if err != nil || got != tc.want {
				t.Fatalf("parseMaxVCPUs(%q) = %d, %v; want %d", tc.output, got, err, tc.want)
			}
		})
	}
	for _, bad := range []string{"", "0\n", "maximum      config         x\n", "current      config         2\n"} {
		if _, err := parseMaxVCPUs(bad); err == nil {
			t.Fatalf("parseMaxVCPUs(%q) accepted invalid output", bad)
		}
	}
}

func TestBlockErrorReportDropsLocalizedClearDisk(t *testing.T) {
	if got := blockErrorReport("未找到错误\n"); got != "" {
		t.Fatalf("localized clear disk = %q", got)
	}
	if got := blockErrorReport("No errors found\n"); got != "" {
		t.Fatalf("english clear disk = %q", got)
	}
	fault := "vda: no space\n"
	if got := blockErrorReport(fault); got != fault {
		t.Fatalf("fault dropped: %q", got)
	}
	if blockErrorsClear("未找到错误\nvda: no space") {
		t.Fatal("mixed report treated as clear")
	}
}

func TestParseBlockDevices(t *testing.T) {
	output := ` Type   Device   Target   Source
------------------------------------------------------------
 file   disk     vda      /var/lib/libvirt/images/vm.qcow2
 file   cdrom    sda      -
 file   disk     vdb      -
`
	devices := ParseBlockDevices(output)
	if len(devices) != 2 {
		t.Fatalf("empty disk source must be dropped, devices = %#v", devices)
	}
	if devices[1].Device != "cdrom" || devices[1].Target != "sda" || devices[1].Source != "-" {
		t.Fatalf("empty cdrom dropped: %#v", devices[1])
	}
	if devices[0].Type != "file" || devices[0].Device != "disk" ||
		devices[0].Target != "vda" || devices[0].Source != "/var/lib/libvirt/images/vm.qcow2" {
		t.Fatalf("unexpected device: %#v", devices[0])
	}
}

func TestParseDomainStats(t *testing.T) {
	output := `Domain: 'web-prod'
  state.state=1
  state.reason=1
  cpu.time=180000000000
  balloon.current=2097152
  balloon.maximum=4194304
  vcpu.current=4
  vcpu.maximum=8
  block.count=2
  block.0.capacity=21474836480
  block.0.rd.bytes=1048576
  block.0.wr.bytes=2097152
  block.1.rd.bytes=1024
  block.1.wr.bytes=2048
  net.count=1
  net.0.rx.bytes=4096
  net.0.tx.bytes=8192

Domain: 'db-staging'
  state.state=5
  state.reason=1
  balloon.maximum=4194304
  vcpu.maximum=4
`
	stats := ParseDomainStats(output)
	if len(stats) != 2 {
		t.Fatalf("stats = %#v", stats)
	}
	if stats[0].Name != "web-prod" || stats[0].State != "running" ||
		stats[0].BalloonCurrent != 2097152 || stats[0].BalloonMaximum != 4194304 ||
		stats[0].CPUTimeNanos != 180000000000 || stats[0].BlockCapacity != 21474836480 ||
		stats[0].BlockReadBytes != 1049600 || stats[0].BlockWriteBytes != 2099200 ||
		stats[0].NetRxBytes != 4096 || stats[0].NetTxBytes != 8192 {
		t.Fatalf("unexpected running stats: %#v", stats[0])
	}
	if stats[1].Name != "db-staging" || stats[1].State != "shut off" {
		t.Fatalf("unexpected stopped stats: %#v", stats[1])
	}
	if stats[0].VCPUs != 4 {
		t.Fatalf("vcpus = %d, want vcpu.current", stats[0].VCPUs)
	}
}

func TestParseDomainStatsCountsVCPUStateLines(t *testing.T) {
	output := `Domain: 'openclaw'
  state.state=1
  cpu.time=426051195000
  vcpu.0.state=1
  vcpu.0.time=100
  vcpu.1.state=1
  vcpu.1.time=100
  vcpu.7.state=1
  vcpu.7.time=100
`
	stats := ParseDomainStats(output)
	if len(stats) != 1 || stats[0].VCPUs != 3 || stats[0].CPUTimeNanos != 426051195000 {
		t.Fatalf("stats = %#v", stats)
	}
}

func TestParseKiBValue(t *testing.T) {
	if got := parseKiBValue("4194304 KiB"); got != 4194304 {
		t.Fatalf("parseKiBValue() = %d", got)
	}
	for _, value := range []string{"", "unknown", "4194304 MiB"} {
		if got := parseKiBValue(value); got != 0 {
			t.Errorf("parseKiBValue(%q) = %d, want 0", value, got)
		}
	}
}

func TestCanonicalDomainInfoKeepsLocalizedRunningGuest(t *testing.T) {
	raw := `Id:             -
名称:           web-01
UUID:           1585ed4d-805a-44d2-a783-2d70c54941e3
OS 类型:        hvm
状态:           运行
CPU:            4
CPU 时间:       12.5s
最大内存:       8388608 KiB
使用的内存:     2097152 KiB
持久:           是
自动启动:       启用
管理的保存:     否
安全性模式:     none
安全性 DOI:     0
`
	info := CanonicalDomainInfo(ParseKeyValue(raw))
	domain := domainFromInfo("web-01", info)
	if domain.State != "running" || domain.Autostart != "enable" || domain.VCPUs != 4 {
		t.Fatalf("localized identity = %#v info=%#v", domain, info)
	}
	if domain.MaxMemoryKiB != 8388608 || domain.UsedMemoryKiB != 2097152 {
		t.Fatalf("localized memory = %#v", domain)
	}
	if info["OS Type"] != "hvm" || info["CPU time"] != "12.5s" || info["Persistent"] != "yes" || info["Managed save"] != "no" {
		t.Fatalf("localized fields = %#v", info)
	}
	stopped := CanonicalDomainInfo(ParseKeyValue("状态:           关闭\n自动启动:       禁用\n"))
	if stopped["State"] != "shut off" || stopped["Autostart"] != "disable" {
		t.Fatalf("stopped guest = %#v", stopped)
	}
	paused := CanonicalDomainInfo(ParseKeyValue("状态:           已暂停\n"))
	if paused["State"] != "paused" {
		t.Fatalf("paused guest = %#v", paused)
	}
	english := CanonicalDomainInfo(ParseKeyValue("State:          running\nCPU(s):         2\nMax memory:     1048576 KiB\nUsed memory:    524288 KiB\nAutostart:      disable\n"))
	if english["State"] != "running" || english["CPU(s)"] != "2" || english["Max memory"] != "1048576 KiB" || english["Used memory"] != "524288 KiB" || english["Autostart"] != "disable" {
		t.Fatalf("english domain info changed: %#v", english)
	}
}

func TestDomainFromInfoPopulatesResourceFields(t *testing.T) {
	domain := domainFromInfo("web-01", map[string]string{
		"Id":          "7",
		"State":       "running",
		"Autostart":   "enable",
		"CPU(s)":      "4",
		"Max memory":  "8388608 KiB",
		"Used memory": "2097152 KiB",
	})
	if domain.Name != "web-01" || domain.ID != "7" || domain.State != "running" || domain.Autostart != "enable" {
		t.Fatalf("unexpected identity fields: %#v", domain)
	}
	if domain.VCPUs != 4 || domain.MaxMemoryKiB != 8388608 || domain.UsedMemoryKiB != 2097152 {
		t.Fatalf("unexpected resource fields: %#v", domain)
	}
}

func TestValidateName(t *testing.T) {
	for _, name := range []string{"--connect", ".", "..", " vm", "vm/one", "vm:1"} {
		if err := ValidateName(name); err == nil {
			t.Errorf("ValidateName(%q) unexpectedly succeeded", name)
		}
	}
	for _, name := range []string{"vm", "vm with space", "default", ".hidden"} {
		if err := ValidateName(name); err != nil {
			t.Errorf("ValidateName(%q) = %v", name, err)
		}
	}
}

func TestForEachIndexBoundsWorkers(t *testing.T) {
	var active, peak, seen atomic.Int32
	forEachIndex(context.Background(), 50, 4, func(int) {
		current := active.Add(1)
		for {
			previous := peak.Load()
			if current <= previous || peak.CompareAndSwap(previous, current) {
				break
			}
		}
		time.Sleep(time.Millisecond)
		active.Add(-1)
		seen.Add(1)
	})
	if got := peak.Load(); got > 4 {
		t.Fatalf("peak concurrency = %d, want <= 4", got)
	}
	if got := seen.Load(); got != 50 {
		t.Fatalf("processed = %d, want 50", got)
	}
}

func TestDetailWarningsReportPartialFailures(t *testing.T) {
	warnings := detailWarnings(errors.New("block"), nil, errors.New("xml"), errors.New("snapshots"), errors.New("backups"), nil, errors.New("memory"), nil, errors.New("guest"), errors.New("power"), errors.New("address"))
	if len(warnings) != 8 {
		t.Fatalf("warnings = %#v, want 8", warnings)
	}
	for _, fragment := range []string{"块设备信息", "XML", "快照", "备份", "guest 内存统计", "guest agent", "电源请求", "客户机 IP"} {
		found := false
		for _, warning := range warnings {
			if strings.Contains(warning, fragment) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("warnings do not mention %s: %#v", fragment, warnings)
		}
	}
	if warnings := detailWarnings(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil); len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %#v", warnings)
	}
}

func TestDetailWarningsIgnoreExpectedOfflineQueries(t *testing.T) {
	offline := errors.New("Requested operation is not valid: domain is not running")
	warnings := detailWarnings(nil, nil, nil, nil, nil, offline, offline, nil, offline, nil, offline)
	if len(warnings) != 0 {
		t.Fatalf("offline queries warned: %#v", warnings)
	}
	zhOffline := errors.New("所需操作无效：域没有在运行")
	warnings = detailWarnings(nil, nil, nil, nil, nil, zhOffline, zhOffline, nil, zhOffline, nil, zhOffline)
	if len(warnings) != 0 {
		t.Fatalf("localized offline queries warned: %#v", warnings)
	}
	agent := errors.New("Guest agent is not responding: QEMU guest agent is not connected")
	warnings = detailWarnings(nil, nil, nil, nil, nil, nil, nil, nil, agent, nil, nil)
	if len(warnings) != 0 {
		t.Fatalf("quiet guest agent warned: %#v", warnings)
	}
}

func TestHostToolRequestRunsRemoteVirshThroughSSH(t *testing.T) {
	cipher, err := secret.New([]byte(strings.Repeat("k", 32)))
	if err != nil {
		t.Fatal(err)
	}
	host := store.Host{ID: "host-1", Name: "remote-kvm", Enabled: true}
	host.URICiphertext, err = cipher.SealFor("host:"+host.ID, "qemu+ssh://root@kvm.example:2222/system?keyfile=%2Frun%2Fid_ed25519")
	if err != nil {
		t.Fatal(err)
	}
	request, err := hostToolRequest(cipher, host, "virsh", []string{"list", "--all", "--name"}, true, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if request.SSH == nil || request.SSH.Host != "kvm.example" || request.SSH.Port != 2222 {
		t.Fatalf("request did not use the remote SSH target: %+v", request)
	}
	if request.ConnectURI != "qemu:///system" {
		t.Fatalf("remote virsh connection URI = %q, want qemu:///system", request.ConnectURI)
	}

	dir := t.TempDir()
	capture := filepath.Join(dir, "argv")
	fakeSSH := filepath.Join(dir, "ssh")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"" + capture + "\"\nprintf 'remote-virsh-ok\\n'\n"
	if err := os.WriteFile(fakeSSH, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	runner := command.NewRunner(config.Config{
		SSHBin: fakeSSH, RemotePATH: "/usr/bin:/bin", MaxOutputBytes: 4096,
		MaxArgs: 128, MaxStdinBytes: 4096, CommandTimeout: 5 * time.Second, MaxTimeout: time.Minute,
	})
	result, err := runner.Run(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result.Stdout, "remote-virsh-ok") {
		t.Fatalf("stdout = %q", result.Stdout)
	}
	raw, err := os.ReadFile(capture)
	if err != nil {
		t.Fatal(err)
	}
	args := string(raw)
	for _, want := range []string{"root@kvm.example", "--connect", "qemu:///system", "virsh", "list"} {
		if !strings.Contains(args, want) {
			t.Errorf("SSH argv missing %q:\n%s", want, args)
		}
	}
	if strings.Contains(args, "qemu+ssh://") {
		t.Fatalf("remote virsh nested qemu+ssh URI:\n%s", args)
	}
}

func TestHostToolRequestRejectsDisabledHost(t *testing.T) {
	cipher, err := secret.New([]byte(strings.Repeat("k", 32)))
	if err != nil {
		t.Fatal(err)
	}
	_, err = hostToolRequest(cipher, store.Host{ID: "host-1", Name: "disabled", Enabled: false}, "virsh", []string{"list"}, true, time.Second)
	if !errors.Is(err, ErrHostDisabled) {
		t.Fatalf("disabled host error = %v", err)
	}
}

func TestHostToolRequestRoutesMultipleRemoteHostsIndependently(t *testing.T) {
	cipher, err := secret.New([]byte(strings.Repeat("m", 32)))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	capture := filepath.Join(dir, "destinations")
	fakeSSH := filepath.Join(dir, "ssh")
	script := `#!/bin/sh
prev=""
dest=""
for arg in "$@"; do
  if [ "$prev" = "--" ]; then dest="$arg"; break; fi
  prev="$arg"
done
printf '%s\n' "$dest" >> "` + capture + `"
case "$dest" in
  root@kvm-a) printf 'host-a\n' ;;
  root@kvm-b) printf 'host-b\n' ;;
  *) exit 9 ;;
esac
`
	if err := os.WriteFile(fakeSSH, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	runner := command.NewRunner(config.Config{
		SSHBin: fakeSSH, RemotePATH: "/usr/bin:/bin", MaxOutputBytes: 4096,
		MaxArgs: 128, MaxStdinBytes: 4096, CommandTimeout: 5 * time.Second, MaxTimeout: time.Minute,
	})
	hosts := []store.Host{
		{ID: "host-a", Name: "kvm-a", Enabled: true},
		{ID: "host-b", Name: "kvm-b", Enabled: true},
	}
	for i, uri := range []string{"qemu+ssh://root@kvm-a/system", "qemu+ssh://root@kvm-b/system"} {
		hosts[i].URICiphertext, err = cipher.SealFor("host:"+hosts[i].ID, uri)
		if err != nil {
			t.Fatal(err)
		}
	}
	for i, want := range []string{"host-a\n", "host-b\n"} {
		request, err := hostToolRequest(cipher, hosts[i], "virsh", []string{"list", "--all", "--name"}, true, 5*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		result, err := runner.Run(context.Background(), request)
		if err != nil {
			t.Fatal(err)
		}
		if result.Stdout != want {
			t.Fatalf("host %s output = %q, want %q", hosts[i].Name, result.Stdout, want)
		}
	}
	raw, err := os.ReadFile(capture)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Fields(string(raw)); strings.Join(got, ",") != "root@kvm-a,root@kvm-b" {
		t.Fatalf("SSH destinations = %v, want each host routed independently", got)
	}
}

func TestParsePowerRequest(t *testing.T) {
	for _, state := range []string{"in shutdown (user)", "关闭 (用户)", "paused (shutting down)"} {
		if got := parsePowerRequest(state); !strings.Contains(got, "ACPI") {
			t.Fatalf("shutdown request %q = %q", state, got)
		}
	}
	for _, state := range []string{"running\n", "running (booted)", "运行 (已引导)", "关闭", "关闭 (关闭)", "关闭 (已销毁)", "shut off", "shut off (shutdown)", "crashed (panicked)"} {
		if got := parsePowerRequest(state); got != "" {
			t.Fatalf("state %q reported a pending shutdown: %q", state, got)
		}
	}
}

func TestPNGSignature(t *testing.T) {
	valid := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 'x'}
	if !pngSignature(valid) {
		t.Fatal("valid PNG signature rejected")
	}
	if pngSignature([]byte("GIF89a")) {
		t.Fatal("non-PNG accepted")
	}
}

func TestGuestAgentTextDropsAccountsAndRawErrors(t *testing.T) {
	raw := "os.name : Example OS\r\nuser.0.name : root\r\nhostname : web-01\r\nuser.count : 1\r\n"
	got := redactGuestAgentText(raw)
	if strings.Contains(got, "root") || strings.Contains(got, "user.") {
		t.Fatalf("guest account leaked: %q", got)
	}
	if !strings.Contains(got, "Example OS") || !strings.Contains(got, "web-01") {
		t.Fatalf("expected fields dropped: %q", got)
	}
	secret := "error: Guest agent is not connected: account=root path=/home/root"
	err := guestAgentError(errors.New(secret), secret)
	if err == nil || strings.Contains(err.Error(), "root") || strings.Contains(err.Error(), "/home/root") {
		t.Fatalf("raw agent error leaked: %v", err)
	}
	if !strings.Contains(err.Error(), "客户机代理未连接") {
		t.Fatalf("offline error = %v", err)
	}
	other := guestAgentError(errors.New("internal error"), "error: argument unsupported: secret-token=abc")
	if other == nil || strings.Contains(other.Error(), "secret-token") || !strings.Contains(other.Error(), "没有返回信息") {
		t.Fatalf("unrelated agent error leaked: %v", other)
	}
}

func TestParseGuestAddresses(t *testing.T) {
	output := ` Name       MAC address          Protocol     Address
-------------------------------------------------------------------------------
 eth0       52:54:00:11:22:33    ipv4         192.0.2.20/24
 lo         00:00:00:00:00:00    ipv6         ::1/128
`
	got := ParseGuestAddresses(output, "guest agent")
	if len(got) != 2 || got[0].Address != "192.0.2.20" || got[0].Prefix != "24" || got[0].Source != "guest agent" {
		t.Fatalf("addresses = %#v", got)
	}
	if got := ParseGuestAddresses("Name  MAC  Protocol  Address\neth0  aa  ipv4  not-an-ip", "lease"); len(got) != 0 {
		t.Fatalf("invalid address accepted: %#v", got)
	}
}

func TestReadableCapacity(t *testing.T) {
	if got := readableCapacity("10737418240 bytes"); got != "10.0 GiB" {
		t.Fatalf("readableCapacity(bytes) = %q", got)
	}
	if got := readableCapacity("10240 KiB"); got != "10.0 MiB" {
		t.Fatalf("readableCapacity(KiB) = %q", got)
	}
	if got := readableCapacity("unknown"); got != "unknown" {
		t.Fatalf("readableCapacity(unknown) = %q", got)
	}
	if got := readableCapacity("1.00 GiB"); got != "1.0 GiB" {
		t.Fatalf("readableCapacity(GiB) = %q", got)
	}
	if got := readableCapacity("196.00 KiB"); got != "196.0 KiB" {
		t.Fatalf("readableCapacity(KiB three letter) = %q", got)
	}
	if got := readableCapacity("0 B"); got != "0 B" {
		t.Fatalf("readableCapacity(zero) = %q", got)
	}
}

func TestFormatMemoryStats(t *testing.T) {
	got, err := formatMemoryStats("actual 8388608\nunused 1048576\nswap_in 4\n")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "当前分配: 8.0 GiB") || !strings.Contains(got, "客户机未使用: 1.0 GiB") || !strings.Contains(got, "换入页: 4") {
		t.Fatalf("formatMemoryStats() = %q", got)
	}
	updated, err := formatMemoryStats("last_update 1764000000\n")
	if err != nil || strings.Contains(updated, "1764000000") || !strings.Contains(updated, "最近更新时间: ") {
		t.Fatalf("formatMemoryStats(last_update) = %q, %v", updated, err)
	}
	if _, err := formatMemoryStats("last_update 9223372036854775808\n"); err == nil || !strings.Contains(err.Error(), "超出可表示范围") {
		t.Fatalf("overflow error = %v", err)
	}
	unreported, err := formatMemoryStats("actual 131072\nlast_update 0\nrss 46284\n")
	if err != nil || strings.Contains(unreported, "1970") || !strings.Contains(unreported, "最近更新时间: 客户机尚未上报") || !strings.Contains(unreported, "当前分配: 128.0 MiB") || !strings.Contains(unreported, "宿主机 RSS: 45.2 MiB") {
		t.Fatalf("formatMemoryStats(last_update 0) = %q, %v", unreported, err)
	}
}

func TestSnapshotMetadataAndOrder(t *testing.T) {
	kind, parent := snapshotMetadata(`<domainsnapshot><name>child</name><parent><name>base</name></parent><disks><disk name="vda" snapshot="external"/></disks></domainsnapshot>`)
	if kind != "external" || parent != "base" {
		t.Fatalf("metadata = %s %s", kind, parent)
	}
	kind, _ = snapshotMetadata(`<domainsnapshot><name>base</name><disks><disk name="vda" snapshot="internal"/></disks></domainsnapshot>`)
	if kind != "internal" {
		t.Fatalf("kind = %s", kind)
	}
	ordered := orderSnapshots([]Snapshot{{Name: "child", Parent: "base"}, {Name: "base"}})
	if len(ordered) != 2 || ordered[0].Name != "base" || ordered[1].Name != "child" || ordered[1].Depth != 1 {
		t.Fatalf("order = %#v", ordered)
	}
	if !snapshotParentName("点点..") || !snapshotParentName("空格 名") {
		t.Fatal("existing parent labels with dots or spaces were dropped")
	}
	if snapshotParentName("") || snapshotParentName("-") || snapshotParentName("bad\nname") || snapshotParentName("bad\x00") {
		t.Fatal("blank, placeholder, or control parent names were kept")
	}
}

func TestSnapshotListParentSurvivesEmptyXMLParent(t *testing.T) {
	child := Snapshot{Name: "child", Parent: "base"}
	kind, parent := snapshotMetadata(`<domainsnapshot><name>child</name><memory snapshot="external"/></domainsnapshot>`)
	applySnapshotMetadata(&child, kind, parent)
	if child.Parent != "base" || child.Kind != "external" {
		t.Fatalf("merged = %#v", child)
	}
	named := Snapshot{Name: "child", Parent: "stale"}
	applySnapshotMetadata(&named, "external", "base")
	if named.Parent != "base" {
		t.Fatalf("xml parent did not replace list parent: %#v", named)
	}
}

func TestParseCheckpointParentColumns(t *testing.T) {
	output := ` Name   Creation Time               Parent
--------------------------------------------
 cp-a   2026-12-21 02:27:16 +0800
 cp-b   2026-12-21 02:27:17 +0800   cp-a
`
	rows := ParseTable(output)
	if len(rows) != 2 {
		t.Fatalf("rows = %#v", rows)
	}
	if rows[0][0] != "cp-a" || rows[0][1] != "2026-12-21 02:27:16 +0800" || strings.TrimSpace(rows[0][2]) != "" {
		t.Fatalf("root row = %#v", rows[0])
	}
	if rows[1][0] != "cp-b" || rows[1][1] != "2026-12-21 02:27:17 +0800" || rows[1][2] != "cp-a" {
		t.Fatalf("child row = %#v", rows[1])
	}
}

func TestSPICEReadsSecureDisplay(t *testing.T) {
	xmlText := `<domain><name>desk</name><devices><graphics type="spice" port="5901" tlsPort="5902" listen="0.0.0.0" passwd="spice-secret"><listen type="address" address="127.0.0.1"/></graphics></devices></domain>`
	var doc domainXML
	if err := xml.Unmarshal([]byte(xmlText), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Devices.Graphics) != 1 || doc.Devices.Graphics[0].TLSPort != 5902 || doc.Devices.Graphics[0].Passwd != "spice-secret" {
		t.Fatalf("graphics = %+v", doc.Devices.Graphics)
	}
	if got := graphicsAddress(doc.Devices.Graphics[0]); got != "127.0.0.1" {
		t.Fatalf("address = %s", got)
	}
	displays := ParseGraphics(xmlText)
	if len(displays) != 1 || displays[0].Type != "spice" || displays[0].Port != 5901 || !displays[0].Password {
		t.Fatalf("displays = %+v", displays)
	}
}

func TestRunBoundedKeepsCallerDeadline(t *testing.T) {
	svc := &Service{}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	time.Sleep(40 * time.Millisecond)
	started := time.Now()
	_, err := svc.runBounded(ctx, "missing", []string{"list"}, 15*time.Second)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want deadline exceeded", err)
	}
	if time.Since(started) > time.Second {
		t.Fatal("expired caller deadline still started a long libvirt read")
	}
}

func TestDomainMissingAcceptsLocalizedLibvirt(t *testing.T) {
	if !domainMissing("error: failed to get domain 'web-copy'") {
		t.Fatal("english missing domain was not recognized")
	}
	if !domainMissing("错误：无法获得域 'web-copy'") {
		t.Fatal("localized missing domain was not recognized")
	}
	if domainMissing("error: failed to connect to the hypervisor") || domainMissing("错误：无法连接到虚拟机监控程序") {
		t.Fatal("connection failure was treated as a missing domain")
	}
}
