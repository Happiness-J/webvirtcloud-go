package web

import (
	"encoding/xml"
	"strings"
)

// missingMemoryDeviceReadOnly is an nvdimm whose target readonly element is
// present but not empty. Persistent memory then has no usable read-only
// marker. A device that omits readonly is not marked, and other memory
// models are not marked. The label size notice is separate and is not
// consulted here. The notice only names the device, never shows the element
// content, and never changes memory.
type missingMemoryDeviceReadOnly struct {
	Model string
}

// memoryDevicesWithoutReadOnly lists nvdimm devices that fill target
// readonly with child content. A device that omits readonly, a device of
// another model, and a guest with no memory device, are not marked. A known
// label size does not count as readonly. A readonly element on a nested
// child, or on another device, is not this value. An empty element is
// usable. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as an unusable read-only marker. The result never
// changes memory and never returns the element content.
func memoryDevicesWithoutReadOnly(domainXML string) []missingMemoryDeviceReadOnly {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Memory []struct {
				Model  string `xml:"model,attr"`
				Target *struct {
					ReadOnly *struct {
						Inner string `xml:",innerxml"`
					} `xml:"readonly"`
				} `xml:"target"`
			} `xml:"memory"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingMemoryDeviceReadOnly
	for _, device := range domain.Devices.Memory {
		if !strings.EqualFold(strings.TrimSpace(device.Model), "nvdimm") || device.Target == nil || device.Target.ReadOnly == nil {
			continue
		}
		if device.Target.ReadOnly.Inner == "" {
			continue
		}
		out = append(out, missingMemoryDeviceReadOnly{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
