package web

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"webvirtcloud-go/internal/command"
	"webvirtcloud-go/internal/libvirt"
)

func hotplugArgs(action, vm, source, network, target string, live bool, devices []libvirt.BlockDevice) ([]string, error) {
	switch action {
	case "disk-attach":
		if err := command.ValidateHotplugDiskSourcePublic(source); err != nil {
			return nil, err
		}
		if target == "" {
			var err error
			target, err = nextVirtioTarget(devices)
			if err != nil {
				return nil, err
			}
		}
		if err := command.ValidateDiskTargetPublic(target); err != nil || !strings.HasPrefix(strings.ToLower(target), "vd") {
			return nil, fmt.Errorf("virtio 磁盘目标无效")
		}
		if diskTargetUsed(devices, target) {
			return nil, fmt.Errorf("virtio 磁盘目标已被占用")
		}
		format, err := virtioDiskFormat(source)
		if err != nil {
			return nil, err
		}
		return withLive([]string{"attach-disk", vm, source, target, "--targetbus", "virtio", "--subdriver", format, "--config"}, live), nil
	case "disk-detach":
		if err := command.ValidateDiskTargetPublic(target); err != nil || !strings.HasPrefix(strings.ToLower(target), "vd") || strings.EqualFold(target, "vda") || !diskTarget(devices, target) {
			return nil, fmt.Errorf("只能热卸载 virtio 数据盘")
		}
		return withLive([]string{"detach-disk", vm, target, "--config"}, live), nil
	case "nic-attach":
		if network == "user" {
			if live {
				return nil, fmt.Errorf("用户态网卡不能热添加，请先关闭虚拟机")
			}
			return []string{"attach-device", vm, "/dev/stdin", "--config"}, nil
		}
		if err := libvirt.ValidateName(network); err != nil {
			return nil, fmt.Errorf("虚拟网络名称无效")
		}
		if live {
			return []string{"attach-interface", vm, "network", network, "--model", "virtio", "--live", "--config"}, nil
		}
		return []string{"attach-device", vm, "/dev/stdin", "--config"}, nil
	case "nic-detach":
		kind := network
		if kind != "network" && kind != "user" {
			return nil, fmt.Errorf("只能断开虚拟网络或用户态网卡")
		}
		if !validMAC(target) {
			return nil, fmt.Errorf("断开网卡必须指定 MAC")
		}
		if live && kind == "user" {
			return nil, fmt.Errorf("用户态网卡不能热断开，请先关闭虚拟机")
		}
		if live {
			return []string{"detach-interface", vm, kind, "--mac", target, "--live", "--config"}, nil
		}
		return []string{"detach-device", vm, "/dev/stdin", "--config"}, nil
	case "cdrom-change":
		if err := command.ValidateDiskTargetPublic(target); err != nil || !opticalTarget(devices, target) {
			return nil, fmt.Errorf("光盘目标无效")
		}
		if source == "" {
			if !opticalHasMedia(devices, target) {
				return nil, fmt.Errorf("光驱是空的，没有光盘可以弹出")
			}
			return withLive([]string{"change-media", vm, target, "--eject", "--config"}, live), nil
		}
		if opticalHasMedia(devices, target) {
			return nil, fmt.Errorf("光驱里已有光盘，请先弹出再放入新的 ISO")
		}
		if !strings.HasPrefix(source, "/") || strings.Contains(source, "..") || !strings.HasSuffix(strings.ToLower(source), ".iso") {
			return nil, fmt.Errorf("光盘介质必须是 ISO 路径")
		}
		if err := opticalISOFile(source); err != nil {
			return nil, err
		}
		return withLive([]string{"change-media", vm, target, "--insert", source, "--config"}, live), nil
	default:
		return nil, fmt.Errorf("未知热插拔操作")
	}
}

func opticalISOFile(source string) error {
	file, err := os.Open(source) // #nosec G304 -- source is an absolute .iso path chosen for one optical drive.
	if err != nil {
		return fmt.Errorf("光盘介质必须是可读的 ISO 文件")
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("光盘介质必须是可读的 ISO 文件")
	}
	header := make([]byte, 0x8006)
	n, err := file.Read(header)
	if err != nil && n == 0 {
		return fmt.Errorf("光盘介质必须是可读的 ISO 文件")
	}
	if n < 0x8006 || string(header[0x8001:0x8006]) != "CD001" {
		return fmt.Errorf("光盘介质不是 ISO 映像")
	}
	return nil
}

func virtioDiskFormat(source string) (string, error) {
	switch strings.ToLower(filepath.Ext(source)) {
	case ".qcow2":
		return "qcow2", nil
	case ".qcow":
		return "qcow", nil
	case ".raw", ".img":
		return "raw", nil
	case ".vmdk":
		return "vmdk", nil
	case ".qed":
		return "qed", nil
	default:
		return "", fmt.Errorf("热添加磁盘需要 qcow2、qcow、raw、img、vmdk 或 qed 文件")
	}
}

func diskTargetUsed(devices []libvirt.BlockDevice, target string) bool {
	target = strings.ToLower(target)
	for _, device := range devices {
		if strings.ToLower(device.Target) == target {
			return true
		}
	}
	return false
}

func nextVirtioTarget(devices []libvirt.BlockDevice) (string, error) {
	used := map[string]bool{}
	for _, device := range devices {
		used[strings.ToLower(device.Target)] = true
	}
	for letter := byte('b'); letter <= byte('z'); letter++ {
		target := "vd" + string(letter)
		if !used[target] {
			return target, nil
		}
	}
	return "", fmt.Errorf("没有可用的 virtio 盘符")
}

func opticalTarget(devices []libvirt.BlockDevice, target string) bool {
	target = strings.ToLower(target)
	for _, device := range devices {
		if strings.EqualFold(device.Device, "cdrom") && strings.ToLower(device.Target) == target {
			return true
		}
	}
	return false
}

func diskTarget(devices []libvirt.BlockDevice, target string) bool {
	target = strings.ToLower(target)
	for _, device := range devices {
		if strings.EqualFold(device.Device, "disk") && strings.ToLower(device.Target) == target {
			return true
		}
	}
	return false
}

func withLive(args []string, live bool) []string {
	if !live {
		return args
	}
	out := make([]string, 0, len(args)+1)
	for _, arg := range args {
		if arg == "--config" {
			out = append(out, "--live")
		}
		out = append(out, arg)
	}
	return out
}

func nicDeviceXML(kind, network, mac string) (string, error) {
	if kind == "user" {
		body := "<interface type='user'>"
		if mac != "" {
			if !validMAC(mac) {
				return "", fmt.Errorf("MAC 地址无效")
			}
			body += "<mac address='" + strings.ToLower(mac) + "'/>"
		}
		return body + "<model type='virtio'/></interface>", nil
	}
	if kind != "network" || libvirt.ValidateName(network) != nil {
		return "", fmt.Errorf("虚拟网络名称无效")
	}
	body := "<interface type='network'><source network='" + network + "'/>"
	if mac != "" {
		if !validMAC(mac) {
			return "", fmt.Errorf("MAC 地址无效")
		}
		body += "<mac address='" + strings.ToLower(mac) + "'/>"
	}
	return body + "<model type='virtio'/></interface>", nil
}

func opticalHasMedia(devices []libvirt.BlockDevice, target string) bool {
	target = strings.ToLower(target)
	for _, device := range devices {
		if strings.EqualFold(device.Device, "cdrom") && strings.ToLower(device.Target) == target {
			source := strings.TrimSpace(device.Source)
			return source != "" && source != "-"
		}
	}
	return false
}
