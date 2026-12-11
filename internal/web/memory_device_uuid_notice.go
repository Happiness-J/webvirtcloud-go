package web

import (
	"encoding/xml"
	"regexp"
	"strings"
)

var memoryDeviceUUIDPattern = regexp.MustCompile(`(?i)^(?:[0-9a-f]{32}|[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12})$`)

// missingMemoryDeviceUUID is a memory device whose uuid element is present
// but empty or not a 32-digit hexadecimal UUID or a hyphenated UUID.
// Hot-plugged memory then has no usable identifier. A device that omits
// uuid is not marked. The memory device model notice is separate and is not
// consulted here. The notice only names the device, never shows the
// identifier, and never changes memory.
type missingMemoryDeviceUUID struct {
	Model string
}

// memoryDevicesWithoutUUID lists memory devices that fill uuid with a blank
// value or a value that is not a 32-digit hexadecimal UUID or a hyphenated
// UUID. A device that omits uuid, and a guest with no memory device, are
// not marked. A uuid on a nested child, or on the guest itself, is not this
// value. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as an empty identifier. The result never changes
// memory and never returns the identifier.
func memoryDevicesWithoutUUID(domainXML string) []missingMemoryDeviceUUID {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Memory []struct {
				Model string  `xml:"model,attr"`
				UUID  *string `xml:"uuid"`
			} `xml:"memory"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingMemoryDeviceUUID
	for _, device := range domain.Devices.Memory {
		if device.UUID == nil || memoryDeviceUUIDPattern.MatchString(strings.TrimSpace(*device.UUID)) {
			continue
		}
		out = append(out, missingMemoryDeviceUUID{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
