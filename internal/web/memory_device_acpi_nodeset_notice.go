package web

import (
	"encoding/xml"
	"strings"
)

// missingMemoryDeviceACPINodeSet is a memory device whose ACPI address
// nodeset is present but blank or not a number, range, exclusion, or a
// comma-separated combination of those. Hot-plugged memory then has no
// usable ACPI node set. An address that omits nodeset is not marked. The
// ACPI index notice is separate and is not consulted here. The notice only
// names the model and never shows the node set or changes memory.
type missingMemoryDeviceACPINodeSet struct {
	Model string
}

// memoryDevicesWithoutACPINodeSet lists memory devices that fill an ACPI
// nodeset without a usable node-set format. A device that omits nodeset,
// and a guest with no memory device, are not marked. A usable ACPI index
// does not count as the node set. A nodeset on a nested child, or on
// another device, is not this value. A definition that cannot be parsed is
// not marked, so a lookup failure is not shown as an unusable node set.
// The result never changes memory and never returns the node set.
func memoryDevicesWithoutACPINodeSet(domainXML string) []missingMemoryDeviceACPINodeSet {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Memory []struct {
				Model   string `xml:"model,attr"`
				Address *struct {
					Type    string  `xml:"type,attr"`
					NodeSet *string `xml:"nodeset,attr"`
				} `xml:"address"`
			} `xml:"memory"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingMemoryDeviceACPINodeSet
	for _, device := range domain.Devices.Memory {
		if device.Address == nil || !strings.EqualFold(strings.TrimSpace(device.Address.Type), "acpi") || device.Address.NodeSet == nil || knownMemoryNodeSet(*device.Address.NodeSet) {
			continue
		}
		out = append(out, missingMemoryDeviceACPINodeSet{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
