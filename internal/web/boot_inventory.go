package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// bootInventory is the firmware and boot state already present in domain XML.
// It is read-only and never changes firmware or boot order.
type bootInventory struct {
	Firmware   string
	SecureBoot string
	TPM        string
	BootOrder  string
	BootMenu   string
	Loader     string
}

// bootXMLParsed reports whether the domain XML can be read. A parse failure
// must not be shown as a firmware finding.
func bootXMLParsed(xmlText string) bool {
	var parsed struct {
		OS struct {
			Firmware string `xml:"firmware,attr"`
		} `xml:"os"`
	}
	return xml.Unmarshal([]byte(xmlText), &parsed) == nil
}

func parseBootInventory(xmlText string) bootInventory {
	var parsed struct {
		OS struct {
			Firmware string `xml:"firmware,attr"`
			Loader   struct {
				Type     string `xml:"type,attr"`
				Secure   string `xml:"secure,attr"`
				ReadOnly string `xml:"readonly,attr"`
				Path     string `xml:",chardata"`
			} `xml:"loader"`
			NVRAM struct {
				Path string `xml:",chardata"`
			} `xml:"nvram"`
			BootMenu struct {
				Enable string `xml:"enable,attr"`
			} `xml:"bootmenu"`
			Boots []struct {
				Dev   string `xml:"dev,attr"`
				Order string `xml:"order,attr"`
			} `xml:"boot"`
		} `xml:"os"`
		Devices struct {
			TPMs []struct {
				Model   string `xml:"model,attr"`
				Backend struct {
					Type    string `xml:"type,attr"`
					Version string `xml:"version,attr"`
				} `xml:"backend"`
			} `xml:"tpm"`
			Disks []struct {
				Device string `xml:"device,attr"`
				Target struct {
					Dev string `xml:"dev,attr"`
				} `xml:"target"`
				Boot struct {
					Order string `xml:"order,attr"`
				} `xml:"boot"`
			} `xml:"disk"`
			Interfaces []struct {
				MAC struct {
					Address string `xml:"address,attr"`
				} `xml:"mac"`
				Boot struct {
					Order string `xml:"order,attr"`
				} `xml:"boot"`
			} `xml:"interface"`
		} `xml:"devices"`
	}
	item := bootInventory{Firmware: "BIOS", SecureBoot: "未启用", TPM: "未配置", BootOrder: "未设置", BootMenu: "关闭"}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return item
	}
	loader := strings.TrimSpace(parsed.OS.Loader.Path)
	item.Loader = loader
	firmware := strings.ToLower(strings.TrimSpace(parsed.OS.Firmware))
	switch {
	case firmware == "efi" || parsed.OS.Loader.Type == "pflash" || strings.Contains(strings.ToLower(loader), "efi") || strings.TrimSpace(parsed.OS.NVRAM.Path) != "":
		item.Firmware = "UEFI"
	case firmware == "bios" || parsed.OS.Loader.Type == "rom" || firmware == "":
		item.Firmware = "BIOS"
	default:
		item.Firmware = "未识别"
	}
	if strings.EqualFold(parsed.OS.Loader.Secure, "yes") {
		item.SecureBoot = "已启用"
	}
	if len(parsed.Devices.TPMs) > 0 {
		tpm := parsed.Devices.TPMs[0]
		version := strings.TrimSpace(tpm.Backend.Version)
		if version == "" {
			version = "未标明版本"
		}
		model := strings.TrimSpace(tpm.Model)
		if model == "" {
			model = "tpm"
		}
		item.TPM = model + " " + version
	}
	var order []string
	names := map[string]string{"hd": "硬盘", "cdrom": "光驱", "network": "网络", "fd": "软盘"}
	for _, boot := range parsed.OS.Boots {
		dev := strings.TrimSpace(boot.Dev)
		if dev == "" {
			continue
		}
		if name := names[dev]; name != "" {
			order = append(order, name)
		} else {
			order = append(order, dev)
		}
	}
	if len(order) == 0 {
		disks := make([]struct {
			Device string
			Target string
			Order  string
		}, 0, len(parsed.Devices.Disks))
		for _, disk := range parsed.Devices.Disks {
			disks = append(disks, struct {
				Device string
				Target string
				Order  string
			}{Device: disk.Device, Target: disk.Target.Dev, Order: disk.Boot.Order})
		}
		ifaces := make([]struct {
			MAC   string
			Order string
		}, 0, len(parsed.Devices.Interfaces))
		for _, iface := range parsed.Devices.Interfaces {
			ifaces = append(ifaces, struct {
				MAC   string
				Order string
			}{MAC: iface.MAC.Address, Order: iface.Boot.Order})
		}
		order = perDeviceBootOrder(disks, ifaces)
	}
	if len(order) > 0 {
		item.BootOrder = strings.Join(order, "，然后")
	}
	if strings.EqualFold(parsed.OS.BootMenu.Enable, "yes") {
		item.BootMenu = "开启"
	}
	return item
}

func perDeviceBootOrder(disks []struct {
	Device string
	Target string
	Order  string
}, interfaces []struct {
	MAC   string
	Order string
}) []string {
	orders := make([]string, 0, len(disks)+len(interfaces))
	labels := make([]string, 0, len(disks)+len(interfaces))
	for _, disk := range disks {
		target := strings.TrimSpace(disk.Target)
		if target == "" {
			target = "未命名设备"
		}
		kind := "磁盘"
		if strings.EqualFold(strings.TrimSpace(disk.Device), "cdrom") {
			kind = "光驱"
		}
		orders = append(orders, strings.TrimSpace(disk.Order))
		labels = append(labels, kind+" "+target)
	}
	for _, iface := range interfaces {
		label := "网卡"
		if mac := strings.TrimSpace(iface.MAC); mac != "" {
			label += " " + mac
		}
		orders = append(orders, strings.TrimSpace(iface.Order))
		labels = append(labels, label)
	}
	return deviceBootLabels(orders, labels)
}

type deviceBootEntry struct {
	order uint64
	label string
}

func deviceBootLabels(orders []string, labels []string) []string {
	entries := make([]deviceBootEntry, 0, len(orders))
	for i, order := range orders {
		if !positiveBootOrder(order) {
			continue
		}
		value, err := strconv.ParseUint(order, 10, 32)
		if err != nil || value == 0 {
			continue
		}
		entries = append(entries, deviceBootEntry{order: value, label: labels[i]})
	}
	for i := 1; i < len(entries); i++ {
		item := entries[i]
		j := i
		for j > 0 && (entries[j-1].order > item.order || (entries[j-1].order == item.order && entries[j-1].label > item.label)) {
			entries[j] = entries[j-1]
			j--
		}
		entries[j] = item
	}
	out := make([]string, 0, len(entries))
	for _, entry := range entries {
		out = append(out, entry.label)
	}
	return out
}
