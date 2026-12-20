package web

import (
	"encoding/xml"
	"strings"
)

// missingSmartcardACPINodeSet is a smartcard whose ACPI nodeset attribute is
// present but empty or not a CPU set. The card then has no usable ACPI node
// set. A card that omits nodeset is not marked. The ACPI index notice is
// separate and is not consulted here. The notice only names the mode, never
// shows the node set, and never changes the device.
type missingSmartcardACPINodeSet struct {
	Mode string
}

// smartcardsWithoutACPINodeSet lists smartcards that fill an ACPI nodeset
// without a CPU set. A card that omits nodeset, and a guest with no
// smartcard, are not marked. A known ACPI index does not count as the node
// set. A nodeset on a nested child, or on another device, is not this value.
// A definition that cannot be parsed is not marked, so a lookup failure is
// not shown as an unusable ACPI node set. The result never changes the device
// and never returns the node set.
func smartcardsWithoutACPINodeSet(domainXML string) []missingSmartcardACPINodeSet {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Smartcards []struct {
				Mode string `xml:"mode,attr"`
				ACPI *struct {
					NodeSet *string `xml:"nodeset,attr"`
				} `xml:"acpi"`
			} `xml:"smartcard"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingSmartcardACPINodeSet
	for _, card := range domain.Devices.Smartcards {
		if card.ACPI == nil || card.ACPI.NodeSet == nil || knownCPUSet(*card.ACPI.NodeSet) {
			continue
		}
		out = append(out, missingSmartcardACPINodeSet{Mode: strings.TrimSpace(card.Mode)})
	}
	return out
}
