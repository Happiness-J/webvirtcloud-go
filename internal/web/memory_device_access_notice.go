package web

import (
	"encoding/xml"
	"strings"
)

// missingMemoryDeviceAccess is a memory device whose access attribute is
// present but not shared or private. Hot-plugged memory then has no usable
// access mode. A device that omits access is not marked. Guest-wide memory
// backing access is separate and is not consulted here. The notice only
// names the device and never changes memory.
type missingMemoryDeviceAccess struct {
	Model string
}

// memoryDevicesWithoutAccess lists memory devices that fill access without
// shared or private. A device that omits access, and a guest with no memory
// device, are not marked. A known guest-wide access mode does not count as
// this device. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an unusable access mode. The result never
// changes memory.
func memoryDevicesWithoutAccess(domainXML string) []missingMemoryDeviceAccess {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Memory []struct {
				Model  string  `xml:"model,attr"`
				Access *string `xml:"access,attr"`
			} `xml:"memory"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingMemoryDeviceAccess
	for _, device := range domain.Devices.Memory {
		if device.Access == nil || memoryAccessMode(device.Access) {
			continue
		}
		out = append(out, missingMemoryDeviceAccess{Model: strings.TrimSpace(device.Model)})
	}
	return out
}

func memoryAccessMode(value *string) bool {
	if value == nil {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(*value)) {
	case "shared", "private":
		return true
	default:
		return false
	}
}
