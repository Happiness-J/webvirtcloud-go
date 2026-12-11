package web

import (
	"encoding/xml"
	"strings"
)

// missingMemoryDeviceACPIIndex is a memory device whose ACPI address index
// is present but empty or not a non-negative integer. Hot-plugged memory
// then has no usable ACPI index. An address that omits index is not marked.
// The memory device address notice is separate and is not consulted here.
// The notice only names the device and never changes memory.
type missingMemoryDeviceACPIIndex struct {
	Model string
}

// memoryDevicesWithoutACPIIndex lists memory devices that fill an ACPI
// address index without a non-negative integer. A device that omits index,
// and a guest with no memory device, are not marked. A known address type
// does not count as the ACPI index. An index on a nested child, or on
// another device, is not this value. A definition that cannot be parsed is
// not marked, so a lookup failure is not shown as an unusable ACPI index.
// The result never changes memory and never returns the index.
func memoryDevicesWithoutACPIIndex(domainXML string) []missingMemoryDeviceACPIIndex {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Memory []struct {
				Model   string `xml:"model,attr"`
				Address *struct {
					Type  string  `xml:"type,attr"`
					Index *string `xml:"index,attr"`
				} `xml:"address"`
			} `xml:"memory"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingMemoryDeviceACPIIndex
	for _, device := range domain.Devices.Memory {
		if device.Address == nil || !strings.EqualFold(strings.TrimSpace(device.Address.Type), "acpi") || device.Address.Index == nil {
			continue
		}
		if nonNegativeIntegerAttr(device.Address.Index) {
			continue
		}
		out = append(out, missingMemoryDeviceACPIIndex{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
