package web

import (
	"encoding/xml"
	"strings"
)

// missingMemoryDeviceDriverPacked is a memory device whose driver packed
// attribute is present but empty or not on or off. Hot-plugged memory then
// has no usable driver packed switch. A driver that omits packed is not
// marked. The memory device model notice is separate and is not consulted
// here. The notice only names the model and never changes memory.
type missingMemoryDeviceDriverPacked struct {
	Model string
}

// memoryDevicesWithoutDriverPacked lists memory devices that fill driver
// packed without on or off. A device that omits packed, and a guest with
// no memory device, are not marked. A known model does not count as the
// packed switch. A packed attribute on a nested child, or on another
// device, is not this value. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as an unusable packed switch.
// The result never changes memory and never returns the packed value.
func memoryDevicesWithoutDriverPacked(domainXML string) []missingMemoryDeviceDriverPacked {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Memory []struct {
				Model  string `xml:"model,attr"`
				Driver *struct {
					Packed *string `xml:"packed,attr"`
				} `xml:"driver"`
			} `xml:"memory"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingMemoryDeviceDriverPacked
	for _, device := range domain.Devices.Memory {
		if device.Driver == nil || device.Driver.Packed == nil || onOffAttribute(device.Driver.Packed) {
			continue
		}
		out = append(out, missingMemoryDeviceDriverPacked{Model: strings.TrimSpace(device.Model)})
	}
	return out
}

func onOffAttribute(value *string) bool {
	if value == nil {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(*value)) {
	case "on", "off":
		return true
	default:
		return false
	}
}
