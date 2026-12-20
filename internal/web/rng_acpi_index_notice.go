package web

import (
	"encoding/xml"
	"strings"
)

// missingRNGACPIIndex is an RNG device whose ACPI index attribute is present
// but empty or not a non-negative integer. The entropy source then has no
// usable ACPI index. A device that omits index is not marked. The RNG model
// notice is separate and is not consulted here. The notice only names the
// model, never shows the index, and never changes the device.
type missingRNGACPIIndex struct {
	Model string
}

// rngsWithoutACPIIndex lists RNG devices that fill an ACPI index without a
// non-negative integer. A device that omits index, and a guest with no RNG
// device, are not marked. A known model does not count as the ACPI index. An
// index on a nested child, or on another device, is not this value. A
// definition that cannot be parsed is not marked, so a lookup failure is not
// shown as an unusable ACPI index. The result never changes the device and
// never returns the index.
func rngsWithoutACPIIndex(domainXML string) []missingRNGACPIIndex {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			RNGs []struct {
				Model string `xml:"model,attr"`
				ACPI  *struct {
					Index *string `xml:"index,attr"`
				} `xml:"acpi"`
			} `xml:"rng"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingRNGACPIIndex
	for _, device := range domain.Devices.RNGs {
		if device.ACPI == nil || device.ACPI.Index == nil || nonNegativeIntegerAttr(device.ACPI.Index) {
			continue
		}
		out = append(out, missingRNGACPIIndex{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
