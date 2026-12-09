package web

import (
	"encoding/xml"
	"strings"
)

// hostdevsWithoutStartupPolicy reports that a readable definition has at
// least one host device whose startupPolicy attribute is present but blank
// or not mandatory, requisite, or optional. The device then has no usable
// startup policy. Omitting startupPolicy is not marked; that is separate
// from the managed notice. The host-device type and managed value are not
// consulted here. A guest with no host device is not marked. A definition
// that cannot be parsed is not marked, so a lookup failure is not shown as
// an invalid policy. The result never changes the device.
func hostdevsWithoutStartupPolicy(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			HostDevs []struct {
				StartupPolicy *string `xml:"startupPolicy,attr"`
			} `xml:"hostdev"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{"mandatory": true, "requisite": true, "optional": true}
	for _, hostdev := range parsed.Devices.HostDevs {
		if hostdev.StartupPolicy != nil && !known[strings.ToLower(strings.TrimSpace(*hostdev.StartupPolicy))] {
			return true
		}
	}
	return false
}
