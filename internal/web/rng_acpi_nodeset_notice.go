package web

import (
	"encoding/xml"
	"strings"
)

// missingRNGACPINodeSet is an RNG device whose ACPI nodeset attribute is
// present but empty or not a CPU set. The entropy source then has no usable
// ACPI node set. A device that omits nodeset is not marked. The ACPI index
// notice is separate and is not consulted here. The notice only names the
// model, never shows the node set, and never changes the device.
type missingRNGACPINodeSet struct {
	Model string
}

// rngsWithoutACPINodeSet lists RNG devices that fill an ACPI nodeset without a
// CPU set. A device that omits nodeset, and a guest with no RNG device, are
// not marked. A known ACPI index does not count as the node set. A nodeset on
// a nested child, or on another device, is not this value. A definition that
// cannot be parsed is not marked, so a lookup failure is not shown as an
// unusable ACPI node set. The result never changes the device and never
// returns the node set.
func rngsWithoutACPINodeSet(domainXML string) []missingRNGACPINodeSet {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			RNGs []struct {
				Model string `xml:"model,attr"`
				ACPI  *struct {
					NodeSet *string `xml:"nodeset,attr"`
				} `xml:"acpi"`
			} `xml:"rng"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingRNGACPINodeSet
	for _, device := range domain.Devices.RNGs {
		if device.ACPI == nil || device.ACPI.NodeSet == nil || knownCPUSet(*device.ACPI.NodeSet) {
			continue
		}
		out = append(out, missingRNGACPINodeSet{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
