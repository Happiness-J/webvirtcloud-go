package web

import (
	"encoding/xml"
	"strings"
)

// missingBalloonACPINodeSet is a memory balloon whose ACPI nodeset attribute
// is present but empty or not a CPU set. The balloon then has no usable ACPI
// node set. A balloon that omits nodeset is not marked. The ACPI index notice
// is separate and is not consulted here. The notice only names the model,
// never shows the node set, and never changes the balloon.
type missingBalloonACPINodeSet struct {
	Model string
}

// balloonsWithoutACPINodeSet lists memory balloons that fill an ACPI nodeset
// without a CPU set. A balloon that omits nodeset, and a guest with no memory
// balloon element, are not marked. A known ACPI index does not count as the
// node set. A nodeset on a nested child, or on another device, is not this
// value. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as an unusable ACPI node set. The result never changes
// the balloon and never returns the node set.
func balloonsWithoutACPINodeSet(domainXML string) []missingBalloonACPINodeSet {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Balloons []struct {
				Model string `xml:"model,attr"`
				ACPI  *struct {
					NodeSet *string `xml:"nodeset,attr"`
				} `xml:"acpi"`
			} `xml:"memballoon"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingBalloonACPINodeSet
	for _, balloon := range domain.Devices.Balloons {
		if balloon.ACPI == nil || balloon.ACPI.NodeSet == nil || knownCPUSet(*balloon.ACPI.NodeSet) {
			continue
		}
		out = append(out, missingBalloonACPINodeSet{Model: strings.TrimSpace(balloon.Model)})
	}
	return out
}
