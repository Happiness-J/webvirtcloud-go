package web

import (
	"encoding/xml"
	"strings"
)

// hostdevsWithoutType reports that a readable definition has at least one
// host device whose type is not one of the known types. The device then has
// no bus type. Whether an IOMMU exists is a separate notice and is not
// consulted here. A guest with no host device is not marked. A definition
// that cannot be parsed is not marked, so a lookup failure is not shown as
// a missing type. The result never changes the device.
func hostdevsWithoutType(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			HostDevs []struct {
				Type string `xml:"type,attr"`
			} `xml:"hostdev"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.HostDevs) == 0 {
		return false
	}
	known := map[string]bool{
		"pci": true, "usb": true, "scsi": true, "scsi_host": true,
		"mdev": true, "storage": true, "misc": true, "net": true,
	}
	for _, hostdev := range parsed.Devices.HostDevs {
		if !known[strings.ToLower(strings.TrimSpace(hostdev.Type))] {
			return true
		}
	}
	return false
}
