package web

import (
	"encoding/xml"
	"strings"
)

// missingVsockACPINodeSet is a vsock device whose ACPI nodeset attribute is
// present but empty or not a CPU set. The socket then has no usable ACPI node
// set. A device that omits nodeset is not marked. The guest socket model and
// ACPI index notices are separate and are not consulted here. The notice only
// names the device and never shows the node set or changes the device.
type missingVsockACPINodeSet struct {
	Label string
}

// vsocksWithoutACPINodeSet lists vsock devices that fill an ACPI nodeset
// without a CPU set. A device that omits nodeset, and a guest with no vsock,
// are not marked. A known model or ACPI index does not count as the node set.
// A nodeset on a nested child, or on another device, is not this value. A
// definition that cannot be parsed is not marked, so a lookup failure is not
// shown as an unusable ACPI node set. The result never changes the device and
// never returns the node set.
func vsocksWithoutACPINodeSet(domainXML string) []missingVsockACPINodeSet {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			VSocks []struct {
				ACPI *struct {
					NodeSet *string `xml:"nodeset,attr"`
				} `xml:"acpi"`
			} `xml:"vsock"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingVsockACPINodeSet
	for _, device := range domain.Devices.VSocks {
		if device.ACPI == nil || device.ACPI.NodeSet == nil || knownCPUSet(*device.ACPI.NodeSet) {
			continue
		}
		out = append(out, missingVsockACPINodeSet{})
	}
	return out
}
