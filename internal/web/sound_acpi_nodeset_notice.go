package web

import (
	"encoding/xml"
	"strings"
)

// missingSoundACPINodeSet is a sound device whose ACPI nodeset attribute is
// present but empty or not a CPU set. The sound device then has no usable
// ACPI node set. A sound device that omits nodeset is not marked. The ACPI
// index notice is separate and is not consulted here. The notice only names
// the model, never shows the node set, and never changes the sound device.
type missingSoundACPINodeSet struct {
	Model string
}

// soundsWithoutACPINodeSet lists sound devices that fill an ACPI nodeset
// without a CPU set. A sound device that omits nodeset, and a guest with no
// sound element, are not marked. A known ACPI index does not count as the
// node set. A nodeset on a nested child, or on another device, is not this
// value. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as an unusable ACPI node set. The result never changes
// the sound device and never returns the node set.
func soundsWithoutACPINodeSet(domainXML string) []missingSoundACPINodeSet {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Sounds []struct {
				Model string `xml:"model,attr"`
				ACPI  *struct {
					NodeSet *string `xml:"nodeset,attr"`
				} `xml:"acpi"`
			} `xml:"sound"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingSoundACPINodeSet
	for _, sound := range domain.Devices.Sounds {
		if sound.ACPI == nil || sound.ACPI.NodeSet == nil || knownCPUSet(*sound.ACPI.NodeSet) {
			continue
		}
		out = append(out, missingSoundACPINodeSet{Model: strings.TrimSpace(sound.Model)})
	}
	return out
}
