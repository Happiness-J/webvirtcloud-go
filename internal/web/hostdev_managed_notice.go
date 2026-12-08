package web

import (
	"encoding/xml"
	"strings"
)

// hostdevsWithoutManaged reports that a readable definition has at least one
// host device whose managed attribute is not yes or no. The device then does
// not say whether the hypervisor detaches and reattaches it. The host-device
// type and driver are separate notices and are not consulted here. A guest
// with no host device is not marked. A definition that cannot be parsed is
// not marked, so a lookup failure is not shown as a missing setting. The
// result never changes the device.
func hostdevsWithoutManaged(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			HostDevs []struct {
				Managed string `xml:"managed,attr"`
			} `xml:"hostdev"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.HostDevs) == 0 {
		return false
	}
	known := map[string]bool{"yes": true, "no": true}
	for _, hostdev := range parsed.Devices.HostDevs {
		if !known[strings.ToLower(strings.TrimSpace(hostdev.Managed))] {
			return true
		}
	}
	return false
}
