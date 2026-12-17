package web

import (
	"encoding/xml"
	"strings"
)

// missingInputACPINodeSet is an input device whose ACPI nodeset attribute is
// present but empty or not a CPU set. The keyboard or pointer then has no
// usable ACPI node set. A device that omits nodeset is not marked. The ACPI
// index notice is separate and is not consulted here. The notice only names
// the type, never shows the node set, and never changes the device.
type missingInputACPINodeSet struct {
	Type string
}

// inputsWithoutACPINodeSet lists input devices that fill an ACPI nodeset
// without a CPU set. A device that omits nodeset, and a guest with no input
// device, are not marked. A known ACPI index does not count as the node set.
// A nodeset on a nested child, or on another device, is not this value. A
// definition that cannot be parsed is not marked, so a lookup failure is not
// shown as an unusable ACPI node set. The result never changes the device and
// never returns the node set.
func inputsWithoutACPINodeSet(domainXML string) []missingInputACPINodeSet {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Inputs []struct {
				Type string `xml:"type,attr"`
				ACPI *struct {
					NodeSet *string `xml:"nodeset,attr"`
				} `xml:"acpi"`
			} `xml:"input"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingInputACPINodeSet
	for _, input := range domain.Devices.Inputs {
		if input.ACPI == nil || input.ACPI.NodeSet == nil || knownCPUSet(*input.ACPI.NodeSet) {
			continue
		}
		out = append(out, missingInputACPINodeSet{Type: strings.TrimSpace(input.Type)})
	}
	return out
}
