package web

import (
	"encoding/xml"
	"strings"
)

// hostdevsWithoutDriver reports that a readable definition has at least one
// host device whose driver name is not kvm or vfio. The device then attaches
// with the default driver. The host-device type is a separate notice and is
// not consulted here. A guest with no host device is not marked. A
// definition that cannot be parsed is not marked, so a lookup failure is
// not shown as a missing driver. The result never changes the device.
func hostdevsWithoutDriver(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			HostDevs []struct {
				Driver struct {
					Name string `xml:"name,attr"`
				} `xml:"driver"`
			} `xml:"hostdev"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.HostDevs) == 0 {
		return false
	}
	known := map[string]bool{"kvm": true, "vfio": true}
	for _, hostdev := range parsed.Devices.HostDevs {
		if !known[strings.ToLower(strings.TrimSpace(hostdev.Driver.Name))] {
			return true
		}
	}
	return false
}
