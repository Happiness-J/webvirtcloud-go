package command

import "testing"

func TestJobMinimumRole(t *testing.T) {
	tests := []struct {
		name    string
		kind    string
		tool    string
		args    []string
		want    string
		wantErr bool
	}{
		{name: "command admin", kind: "command", tool: "virsh", args: []string{"list"}, want: RoleAdmin},
		{name: "command zero argument", kind: "command", tool: "virt-what", want: RoleAdmin},
		{name: "command qemu", kind: "command", tool: "qemu-img", args: []string{"info", "a"}, want: RoleAdmin},
		{name: "host test", kind: "host-test", tool: "virsh", args: []string{"version"}, want: RoleOperator},
		{name: "host health", kind: "host-test", tool: "virt-host-validate", args: []string{"--quiet", "qemu"}, want: RoleOperator},
		{name: "host sensors", kind: "host-power", tool: "sensors", args: []string{"-u"}, want: RoleAdmin},
		{name: "host ksm", kind: "host-action", tool: "virsh", args: []string{"node-memory-tune", "--shm-merge-across-nodes", "1"}, want: RoleAdmin},
		{name: "host ksm rejects other command", kind: "host-action", tool: "virsh", args: []string{"shutdown", "vm"}, wantErr: true},
		{name: "host ksm rejects bad value", kind: "host-action", tool: "virsh", args: []string{"node-memory-tune", "--shm-merge-across-nodes", "2"}, wantErr: true},
		{name: "host ksm rejects positional name", kind: "host-action", tool: "virsh", args: []string{"node-memory-tune", "shm-merge", "0"}, wantErr: true},
		{name: "host ksm off", kind: "host-action", tool: "virsh", args: []string{"node-memory-tune", "--shm-merge-across-nodes", "0"}, want: RoleAdmin},
		{name: "host ksm rejects bare flag", kind: "host-action", tool: "virsh", args: []string{"node-memory-tune", "--shm-merge-across-nodes"}, wantErr: true},
		{name: "vm action", kind: "vm-action", tool: "virsh", args: []string{"destroy", "vm"}, want: RoleOperator},
		{name: "nic advanced", kind: "vm-nic", tool: "virt-xml", args: []string{"vm", "--edit", "mac=52:54:00:11:22:33", "--network", "access=10,mtu.size=1500,link=up"}, want: RoleOperator},
		{name: "firewall", kind: "vm-firewall", tool: "virt-xml", args: []string{"vm", "--edit", "mac=52:54:00:11:22:33", "--network", "filterref.filter=clean-traffic"}, want: RoleOperator},
		{name: "firewall rejects port list", kind: "vm-firewall", tool: "virt-xml", args: []string{"vm", "--edit", "mac=52:54:00:11:22:33", "--network", "filterref=clean-traffic,in,tcp,22,antispoof"}, wantErr: true},
		{name: "gdb stub", kind: "vm-debug", tool: "virt-xml", args: []string{"vm", "--edit", "--qemu-commandline", "-gdb tcp:127.0.0.1:1234"}, want: RoleAdmin},
		{name: "video model", kind: "vm-video", tool: "virt-xml", args: []string{"vm", "--edit", "--video", "model=qxl,vram=65536"}, want: RoleOperator},
		{name: "nvme controller", kind: "vm-disk-controller", tool: "virt-xml", args: []string{"vm", "--edit", "target=vda", "--disk", "bus=nvme,queues=4"}, want: RoleOperator},
		{name: "guest profile", kind: "vm-profile", tool: "virt-xml", args: []string{"vm", "--edit", "--features", "acpi=on", "--clock", "offset=utc,timer_kvm.present=yes"}, want: RoleOperator},
		{name: "vm boot order", kind: "vm-boot", tool: "virt-xml", args: []string{"vm", "--edit", "--boot", "network,hd,menu=on"}, want: RoleOperator},
		{name: "vm create default path", kind: "vm-create", tool: "virt-install", args: []string{"--name", "web-01", "--vcpus", "2,sockets=1,cores=2,threads=1", "--memory", "4096", "--disk", "size=40,format=qcow2,bus=virtio", "--osinfo", "generic", "--graphics", "vnc,listen=127.0.0.1", "--noautoconsole", "--import", "--boot", "hd,menu=off", "--rng", "/dev/urandom", "--cpu", "host-model", "--video", "model=virtio,vram=65536"}, want: RoleOperator},
		{name: "vm create blank disk", kind: "vm-create", tool: "virt-install", args: []string{"--name", "vm", "--vcpus", "2", "--memory", "4096", "--disk", "size=40,format=qcow2", "--osinfo", "generic", "--graphics", "vnc,listen=127.0.0.1", "--noautoconsole", "--import"}, want: RoleOperator},
		{name: "vm create spice", kind: "vm-create", tool: "virt-install", args: []string{"--name", "vm", "--vcpus", "2", "--memory", "4096", "--disk", "size=40,format=qcow2", "--osinfo", "generic", "--graphics", "spice,listen=127.0.0.1", "--noautoconsole", "--import"}, want: RoleOperator},
		{name: "vm create headless", kind: "vm-create", tool: "virt-install", args: []string{"--name", "vm", "--vcpus", "1,sockets=1,cores=1,threads=1", "--memory", "2048", "--disk", "size=20,format=qcow2,bus=virtio", "--osinfo", "generic", "--noautoconsole", "--import", "--boot", "hd,menu=off", "--rng", "/dev/urandom", "--cpu", "host-model", "--video", "model=none"}, want: RoleOperator},
		{name: "vm create iso and network", kind: "vm-create", tool: "virt-install", args: []string{"--name", "vm", "--vcpus", "2", "--memory", "4096", "--disk", "size=40,format=qcow2", "--osinfo", "debian13", "--graphics", "vnc,listen=127.0.0.1", "--noautoconsole", "--cdrom", "/isos/debian.iso", "--network", "network=default"}, want: RoleOperator},
		{name: "vm create no network", kind: "vm-create", tool: "virt-install", args: []string{"--name", "vm", "--vcpus", "1", "--memory", "1024", "--disk", "size=1,format=qcow2", "--osinfo", "generic", "--graphics", "vnc,listen=127.0.0.1", "--noautoconsole", "--import", "--network", "none"}, want: RoleOperator},
		{name: "vm create rejects modeled none network", kind: "vm-create", tool: "virt-install", args: []string{"--name", "vm", "--vcpus", "1", "--memory", "1024", "--disk", "size=1,format=qcow2", "--osinfo", "generic", "--graphics", "vnc,listen=127.0.0.1", "--noautoconsole", "--import", "--network", "none,model=virtio"}, wantErr: true},
		{name: "USB attach dynamic target", kind: "vm-action", tool: "virsh", args: []string{"attach-disk", "vm", "/dev/disk/by-id/usb-drive", "sdb", "--targetbus", "usb", "--live"}, want: RoleOperator},
		{name: "virtio file attach", kind: "vm-action", tool: "virsh", args: []string{"attach-disk", "vm", "/var/lib/libvirt/images/data.qcow2", "vdb", "--targetbus", "virtio", "--subdriver", "qcow2", "--live", "--config"}, want: RoleOperator},
		{name: "USB detach target", kind: "vm-action", tool: "virsh", args: []string{"detach-disk", "vm", "sdb", "--live"}, want: RoleOperator},
		{name: "hostdev attach", kind: "vm-action", tool: "virsh", args: []string{"attach-device", "vm", "--config"}, want: RoleOperator},
		{name: "hostdev detach", kind: "vm-action", tool: "virsh", args: []string{"detach-device", "vm", "--live"}, want: RoleOperator},
		{name: "vm delete metadata", kind: "vm-action", tool: "virsh", args: []string{"undefine", "vm", "--snapshots-metadata", "--checkpoints-metadata", "--nvram"}, want: RoleAdmin},
		{name: "desktop start", kind: "vm-action", tool: "virsh", args: []string{"start", "vm"}, want: RoleDesktop},
		{name: "desktop shutdown", kind: "vm-action", tool: "virsh", args: []string{"shutdown", "vm"}, want: RoleDesktop},
		{name: "vm undefine", kind: "vm-action", tool: "virsh", args: []string{"undefine", "vm"}, want: RoleAdmin},
		{name: "vm snapshot", kind: "vm-action", tool: "virsh", args: []string{"snapshot-create-as", "vm", "snap"}, want: RoleOperator},
		{name: "vm snapshot revert", kind: "vm-action", tool: "virsh", args: []string{"snapshot-revert", "vm", "snap"}, want: RoleOperator},
		{name: "vm snapshot delete", kind: "vm-action", tool: "virsh", args: []string{"snapshot-delete", "vm", "snap"}, want: RoleOperator},
		{name: "vm backup", kind: "vm-action", tool: "virsh", args: []string{"checkpoint-create-as", "vm", "--name", "nightly"}, want: RoleOperator},
		{name: "vm autostart disable", kind: "vm-action", tool: "virsh", args: []string{"autostart", "--disable", "vm"}, want: RoleOperator},
		{name: "storage grow", kind: "storage-action", tool: "virsh", args: []string{"vol-resize", "--pool", "images", "--delta", "disk.qcow2", "10G"}, want: RoleOperator},
		{name: "storage shrink", kind: "storage-action", tool: "virsh", args: []string{"vol-resize", "--pool", "images", "--delta", "--shrink", "disk.qcow2", "10G"}, want: RoleOperator},
		{name: "network start", kind: "network-action", tool: "virsh", args: []string{"net-start", "default"}, want: RoleOperator},
		{name: "network define", kind: "network-action", tool: "virsh", args: []string{"net-define", "/dev/stdin"}, want: RoleOperator},
		{name: "network delete", kind: "network-action", tool: "virsh", args: []string{"net-undefine", "lab"}, want: RoleOperator},
		{name: "network leases", kind: "network-action", tool: "virsh", args: []string{"net-dhcp-leases", "default"}, want: RoleOperator},
		{name: "pool define", kind: "storage-action", tool: "virsh", args: []string{"pool-define", "/dev/stdin"}, want: RoleOperator},
		{name: "pool move", kind: "storage-action", tool: "virsh", args: []string{"vol-download", "disk.qcow2", "/var/lib/libvirt/images/.wvc-move-disk.qcow2", "--pool", "images"}, want: RoleOperator},
		{name: "pool move pre-create", kind: "storage-action", tool: "virsh", args: []string{"vol-create-as", "images", "disk.qcow2", "67108864", "--format", "qcow2"}, want: RoleOperator},
		{name: "pool delete", kind: "storage-action", tool: "virsh", args: []string{"pool-undefine", "images"}, want: RoleOperator},
		{name: "storage capacity", kind: "storage-action", tool: "virsh", args: []string{"pool-info", "images"}, want: RoleOperator},
		{name: "online disk grow", kind: "disk-action", tool: "virsh", args: []string{"blockresize", "vm", "vda", "50000000000"}, want: RoleOperator},
		{name: "image convert", kind: "disk-action", tool: "qemu-img", args: []string{"convert", "-p", "-f", "qcow2", "-O", "vmdk", "/var/lib/libvirt/images/disk.qcow2", "/var/lib/libvirt/images/disk.vmdk"}, want: RoleOperator},
		{name: "offline disk shrink", kind: "disk-action", tool: "qemu-img", args: []string{"resize", "--shrink", "/var/lib/libvirt/images/vm.qcow2", "-10G"}, want: RoleOperator},
		{name: "vm cpu persistent", kind: "vm-resource", tool: "virsh", args: []string{"setvcpus", "vm", "8", "--config"}, want: RoleOperator},
		{name: "vm cpu live persistent", kind: "vm-resource", tool: "virsh", args: []string{"setvcpus", "vm", "8", "--live", "--config"}, want: RoleOperator},
		{name: "vm cpu maximum", kind: "vm-resource", tool: "virsh", args: []string{"setvcpus", "vm", "16", "--maximum", "--config"}, want: RoleOperator},
		{name: "vm memory live persistent", kind: "vm-resource", tool: "virsh", args: []string{"setmem", "vm", "8388608", "--live", "--config"}, want: RoleOperator},
		{name: "missing args", kind: "host-test", tool: "virsh", wantErr: true},
		{name: "wrong command tool", kind: "command", tool: "unknown", args: []string{"list"}, wantErr: true},
		{name: "wrong vm tool", kind: "vm-action", tool: "qemu-img", args: []string{"info", "a"}, wantErr: true},
		{name: "vm rejects sensitive command", kind: "vm-action", tool: "virsh", args: []string{"secret-get-value", "secret"}, wantErr: true},
		{name: "vm rejects option injection", kind: "vm-action", tool: "virsh", args: []string{"start", "--connect"}, wantErr: true},
		{name: "vm rejects extra arguments", kind: "vm-action", tool: "virsh", args: []string{"destroy", "vm", "--graceful"}, wantErr: true},
		{name: "snapshot revert rejects extra flag", kind: "vm-action", tool: "virsh", args: []string{"snapshot-revert", "vm", "snap", "--running"}, wantErr: true},
		{name: "snapshot revert rejects missing name", kind: "vm-action", tool: "virsh", args: []string{"snapshot-revert", "vm"}, wantErr: true},
		{name: "snapshot create rejects traversal", kind: "vm-action", tool: "virsh", args: []string{"snapshot-create-as", "vm", "../snap"}, wantErr: true},
		{name: "snapshot create rejects leading dash", kind: "vm-action", tool: "virsh", args: []string{"snapshot-create-as", "vm", "--quiesce"}, wantErr: true},
		{name: "snapshot create quiesce rejects traversal", kind: "vm-action", tool: "virsh", args: []string{"snapshot-create-as", "vm", "../snap", "--quiesce"}, wantErr: true},
		{name: "snapshot create accepts spaced name", kind: "vm-action", tool: "virsh", args: []string{"snapshot-create-as", "web prod", "before upgrade"}, want: RoleOperator},
		{name: "vm delete rejects unsafe storage selector", kind: "vm-action", tool: "virsh", args: []string{"undefine", "vm", "--storage", "vda"}, wantErr: true},
		{name: "USB detach rejects path", kind: "vm-action", tool: "virsh", args: []string{"detach-disk", "vm", "/dev/sdb", "--live"}, wantErr: true},
		{name: "USB attach rejects raw device", kind: "vm-action", tool: "virsh", args: []string{"attach-disk", "vm", "/dev/sdb", "sdb", "--targetbus", "usb", "--live"}, wantErr: true},
		{name: "USB attach rejects by-id traversal", kind: "vm-action", tool: "virsh", args: []string{"attach-disk", "vm", "/dev/disk/by-id/../sda", "sdb", "--targetbus", "usb", "--live"}, wantErr: true},
		{name: "virtio attach rejects traversal", kind: "vm-action", tool: "virsh", args: []string{"attach-disk", "vm", "/var/lib/libvirt/images/../secret.qcow2", "vdb", "--targetbus", "virtio", "--subdriver", "qcow2", "--live", "--config"}, wantErr: true},
		{name: "virtio attach rejects omitted format", kind: "vm-action", tool: "virsh", args: []string{"attach-disk", "vm", "/var/lib/libvirt/images/data.qcow2", "vdb", "--targetbus", "virtio", "--live", "--config"}, wantErr: true},
		{name: "virtio attach rejects unknown format", kind: "vm-action", tool: "virsh", args: []string{"attach-disk", "vm", "/var/lib/libvirt/images/data.qcow2", "vdb", "--targetbus", "virtio", "--subdriver", "bochs", "--live", "--config"}, wantErr: true},
		{name: "cdrom config insert", kind: "vm-action", tool: "virsh", args: []string{"change-media", "vm", "sda", "--insert", "/var/lib/libvirt/images/tools.iso", "--config"}, want: RoleOperator},
		{name: "virtio attach rejects non virtio target", kind: "vm-action", tool: "virsh", args: []string{"attach-disk", "vm", "/var/lib/libvirt/images/data.qcow2", "sdb", "--targetbus", "virtio", "--subdriver", "qcow2", "--live", "--config"}, wantErr: true},
		{name: "offline nic attach uses device xml", kind: "vm-action", tool: "virsh", args: []string{"attach-device", "vm", "/dev/stdin", "--config"}, want: RoleOperator},
		{name: "vm create rejects hugepages", kind: "vm-create", tool: "virt-install", args: []string{"--name", "vm", "--vcpus", "2", "--memory", "4096", "--disk", "size=40,format=qcow2", "--osinfo", "generic", "--graphics", "vnc,listen=127.0.0.1", "--noautoconsole", "--import", "--memorybacking", "hugepages,page.size=2"}, wantErr: true},
		{name: "vm create rejects alternate graphics", kind: "vm-create", tool: "virt-install", args: []string{"--name", "vm", "--vcpus", "2", "--memory", "4096", "--disk", "size=40,format=qcow2", "--osinfo", "generic", "--graphics", "vnc,listen=0.0.0.0", "--noautoconsole", "--import"}, wantErr: true},
		{name: "vm create rejects graphics without console flag", kind: "vm-create", tool: "virt-install", args: []string{"--name", "vm", "--vcpus", "2", "--memory", "4096", "--disk", "size=40,format=qcow2", "--osinfo", "generic", "--graphics", "none", "--import"}, wantErr: true},
		{name: "host test rejects other commands", kind: "host-test", tool: "virsh", args: []string{"nodeinfo"}, wantErr: true},
		{name: "host health rejects unsupported hypervisor", kind: "host-test", tool: "virt-host-validate", args: []string{"qemu", "--help"}, wantErr: true},
		{name: "host health rejects xen", kind: "host-test", tool: "virt-host-validate", args: []string{"--quiet", "xen"}, wantErr: true},
		{name: "host health rejects vmx", kind: "host-test", tool: "virt-host-validate", args: []string{"vmx"}, wantErr: true},
		{name: "host health rejects test driver", kind: "host-test", tool: "virt-host-validate", args: []string{"test"}, wantErr: true},
		{name: "host health allows ch", kind: "host-test", tool: "virt-host-validate", args: []string{"--quiet", "ch"}, want: RoleOperator},
		{name: "unknown kind", kind: "unknown", tool: "virsh", args: []string{"list"}, wantErr: true},
		{name: "storage rejects unknown action", kind: "storage-action", tool: "virsh", args: []string{"vol-wipe", "disk"}, wantErr: true},
		{name: "storage rejects invalid amount", kind: "storage-action", tool: "virsh", args: []string{"vol-resize", "--pool", "images", "--delta", "disk.qcow2", "10X"}, wantErr: true},
		{name: "network rejects option injection", kind: "network-action", tool: "virsh", args: []string{"net-start", "--all"}, wantErr: true},
		{name: "network dhcp range", kind: "network-action", tool: "virsh", args: []string{"net-update", "lab", "delete", "ip-dhcp-range", "<range start='192.0.2.10' end='192.0.2.50'/>", "--config", "--live"}, want: RoleOperator},
		{name: "network dhcp host", kind: "network-action", tool: "virsh", args: []string{"net-update", "lab", "add", "ip-dhcp-host", "<host mac='52:54:00:aa:bb:cc' ip='192.0.2.40'/>", "--config"}, want: RoleOperator},
		{name: "network dhcp rejects partial xml", kind: "network-action", tool: "virsh", args: []string{"net-update", "lab", "add", "ip-dhcp-host", "<host mac='52:54:00:aa:bb:cc'/>", "--config"}, wantErr: true},
		{name: "nic detach", kind: "vm-action", tool: "virsh", args: []string{"detach-interface", "vm", "network", "--mac", "52:54:00:aa:bb:cc", "--live", "--config"}, want: RoleOperator},
		{name: "nic detach rejects missing mac", kind: "vm-action", tool: "virsh", args: []string{"detach-interface", "vm", "network", "--mac", "", "--live", "--config"}, wantErr: true},

		{name: "disk rejects sign mismatch", kind: "disk-action", tool: "qemu-img", args: []string{"resize", "--shrink", "/var/lib/libvirt/images/vm.qcow2", "+10G"}, wantErr: true},
		{name: "disk rejects relative path", kind: "disk-action", tool: "qemu-img", args: []string{"resize", "vm.qcow2", "+10G"}, wantErr: true},
		{name: "vm resource rejects option injection", kind: "vm-resource", tool: "virsh", args: []string{"setvcpus", "--connect", "4", "--config"}, wantErr: true},
		{name: "vm resource rejects unbounded cpu", kind: "vm-resource", tool: "virsh", args: []string{"setvcpus", "vm", "2048", "--config"}, wantErr: true},
		{name: "vm resource rejects unknown flags", kind: "vm-resource", tool: "virsh", args: []string{"setmem", "vm", "8388608", "--current"}, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := JobMinimumRole(tc.kind, tc.tool, tc.args)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("JobMinimumRole() = %q, nil; want error", got)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("JobMinimumRole() = %q, %v; want %q, nil", got, err, tc.want)
			}
		})
	}
}

func TestRoleAllows(t *testing.T) {
	tests := []struct {
		role, minimum string
		want          bool
	}{
		{RoleAdmin, RoleAdmin, true},
		{RoleOperator, RoleAdmin, false},
		{RoleAdmin, RoleOperator, true},
		{RoleOperator, RoleOperator, true},
		{RoleDesktop, RoleDesktop, true},
		{RoleDesktop, RoleOperator, false},
		{"viewer", RoleOperator, false},
		{RoleAdmin, "unknown", false},
	}
	for _, tc := range tests {
		if got := RoleAllows(tc.role, tc.minimum); got != tc.want {
			t.Errorf("RoleAllows(%q, %q) = %v, want %v", tc.role, tc.minimum, got, tc.want)
		}
	}
}

func TestValidateHostdevXML(t *testing.T) {
	if err := ValidateHostdevXML("<hostdev mode='subsystem' type='usb' managed='yes'><source><vendor id='0x0781'/><product id='0x5581'/></source></hostdev>"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateHostdevXML("<disk type='block' device='lun'><driver name='qemu' type='raw' cache='none' io='native'/><source dev='/dev/disk/by-id/scsi-data'/><target dev='sdb' bus='scsi'/></disk>"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateHostdevXML("<hostdev mode='subsystem' type='pci' managed='yes'></hostdev>"); err == nil {
		t.Fatal("unexpected device accepted")
	}
}

func TestStartRejectsUnsupportedManagedFlag(t *testing.T) {
	if _, err := JobMinimumRole("vm-action", "virsh", []string{"start", "web"}); err != nil {
		t.Fatal(err)
	}
	if _, err := JobMinimumRole("vm-action", "virsh", []string{"start", "web", "--paused"}); err != nil {
		t.Fatal(err)
	}
	if _, err := JobMinimumRole("vm-action", "virsh", []string{"start", "web", "--managed"}); err == nil {
		t.Fatal("virsh start --managed accepted")
	}
}

func TestFailoverDefinePath(t *testing.T) {
	if _, err := JobMinimumRole("vm-action", "virsh", []string{"create", "/var/lib/libvirt/images/ha/web.xml", "--validate"}); err != nil {
		t.Fatal(err)
	}
	if _, err := JobMinimumRole("vm-action", "virsh", []string{"create", "/tmp/web.xml", "--validate"}); err == nil {
		t.Fatal("create outside the shared ha directory accepted")
	}
	if _, err := JobMinimumRole("vm-action", "virsh", []string{"define", "/var/lib/libvirt/images/ha/web.xml", "--start"}); err == nil {
		t.Fatal("virsh define does not accept --start")
	}
	if _, err := JobMinimumRole("vm-action", "virsh", []string{"define", "/var/lib/libvirt/images/ha/web.xml"}); err != nil {
		t.Fatal(err)
	}
	if _, err := JobMinimumRole("vm-action", "virsh", []string{"define", "/tmp/web.xml"}); err != nil {
		t.Fatal(err)
	}
	if _, err := JobMinimumRole("vm-action", "virsh", []string{"define", "/tmp/../web.xml"}); err == nil {
		t.Fatal("path traversal accepted")
	}
	if _, err := JobMinimumRole("vm-action", "virsh", []string{"start", "web", "--file", "/var/lib/libvirt/images/ha/web.xml"}); err == nil {
		t.Fatal("virsh start does not accept --file")
	}
}

func TestBackupPolicyJobRole(t *testing.T) {
	role, err := JobMinimumRole("backup-policy", "virsh", []string{"checkpoint-create-as", "web", "--name", "auto-20260102-030405"})
	if err != nil || role != RoleOperator {
		t.Fatalf("backup policy role = %q, %v", role, err)
	}
	for _, args := range [][]string{
		{"snapshot-create-as", "web", "auto"},
		{"checkpoint-create-as", "web", "--name", "auto-20260102-030405", "--retain", "3"},
		{"checkpoint-create-as", "web", "--name", "auto", "--diskspec", "vda,checkpoint=bitmap"},
	} {
		if _, err := JobMinimumRole("backup-policy", "virsh", args); err == nil {
			t.Fatalf("unexpected backup command accepted: %#v", args)
		}
	}
}

func TestExternalDiskSnapshotJobPolicy(t *testing.T) {
	args := []string{"snapshot-create-as", "web prod", "before upgrade", "--disk-only", "--atomic", "--diskspec", "vda,snapshot=external,file=/var/lib/libvirt/images/before upgrade-vda.qcow2"}
	role, err := JobMinimumRole("vm-action", "virsh", args)
	if err != nil || role != RoleOperator {
		t.Fatalf("external snapshot role = %q %v", role, err)
	}
	rejected := [][]string{
		{"snapshot-create-as", "web", "snap", "--disk-only"},
		{"snapshot-create-as", "web", "snap", "--disk-only", "--atomic", "--diskspec", "vda,snapshot=external,file=/var/lib/libvirt/images/other-vda.qcow2"},
		{"snapshot-create-as", "web", "snap", "--disk-only", "--atomic", "--diskspec", "vda,snapshot=external,file=/var/lib/libvirt/images/../snap-vda.qcow2"},
		{"snapshot-create-as", "web", "snap", "--disk-only", "--atomic", "--diskspec", "../vda,snapshot=external,file=/var/lib/libvirt/images/snap-vda.qcow2"},
		{"snapshot-create-as", "web", "../snap", "--disk-only", "--atomic", "--diskspec", "vda,snapshot=external,file=/var/lib/libvirt/images/../snap-vda.qcow2"},
		append(args, "--quiesce"),
	}
	for _, args := range rejected {
		if _, err := JobMinimumRole("vm-action", "virsh", args); err == nil {
			t.Fatalf("external snapshot args accepted: %#v", args)
		}
	}
}

func TestGuestAgentFilesystemFreeze(t *testing.T) {
	role, err := JobMinimumRole("vm-action", "virsh", []string{"domfsfreeze", "web"})
	if err != nil || role != RoleOperator {
		t.Fatalf("freeze role = %q %v", role, err)
	}
	role, err = JobMinimumRole("vm-action", "virsh", []string{"domfsthaw", "web"})
	if err != nil || role != RoleOperator {
		t.Fatalf("thaw role = %q %v", role, err)
	}
	for _, args := range [][]string{
		{"domfsfreeze", "web", "--mountpoint", "/"},
		{"domfsthaw"},
		{"domfsfreeze", "../web"},
	} {
		if _, err := JobMinimumRole("vm-action", "virsh", args); err == nil {
			t.Fatalf("filesystem freeze args accepted: %#v", args)
		}
	}
	if _, err := JobMinimumRole("vm-action", "virsh", []string{"qemu-agent-command", "web", "guest-exec"}); err == nil {
		t.Fatal("arbitrary guest command accepted")
	}
}

func TestVMTransferRoleIsolation(t *testing.T) {
	define := []string{"define", "/var/lib/libvirt/exports/web-01.xml"}
	role, err := JobMinimumRole("vm-action", "virsh", define)
	if err != nil || role != RoleOperator {
		t.Fatalf("import role = %q %v", role, err)
	}
	if RoleAllows("viewer", role) || RoleAllows("desktop", role) {
		t.Fatal("viewer or desktop may import a domain")
	}
	if !RoleAllows("operator", role) || !RoleAllows("admin", role) {
		t.Fatal("operator or admin cannot import a domain")
	}
	dump := []string{"dumpxml", "--inactive", "web-01"}
	role, err = JobMinimumRole("vm-action", "virsh", dump)
	if err != nil || role != RoleOperator {
		t.Fatalf("export role = %q %v", role, err)
	}
	if RoleAllows("viewer", role) {
		t.Fatal("viewer may export a domain")
	}
	for _, args := range [][]string{
		{"dumpxml", "web-01", "--security-info"},
		{"dumpxml", "--security-info", "web-01"},
		{"dumpxml", "--inactive", "web-01", "--security-info"},
	} {
		if _, err := JobMinimumRole("vm-action", "virsh", args); err == nil {
			t.Fatalf("security dump accepted: %#v", args)
		}
	}
}

func TestValidateUSBBlockPath(t *testing.T) {
	if err := ValidateDevicePathPublic("/dev/disk/by-id/usb-data"); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/dev/sdb", "/dev/disk/by-id/../sda", "/dev/disk/by-id/usb/data", "/dev/disk/by-id/", " /dev/disk/by-id/usb-data"} {
		if err := ValidateDevicePathPublic(path); err == nil {
			t.Fatalf("accepted %q", path)
		}
	}
}
