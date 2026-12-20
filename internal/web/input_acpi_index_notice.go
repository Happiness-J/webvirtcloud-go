package web

import (
	"encoding/xml"
	"strings"
)

// missingInputACPIIndex is an input device whose ACPI index attribute is
// present but empty or not a non-negative integer. The keyboard or pointer
// then has no usable ACPI index. A device that omits index is not marked.
// The input alias notice is separate and is not consulted here. The notice
// only names the type, never shows the index, and never changes the device.
type missingInputACPIIndex struct {
	Type string
}

// inputsWithoutACPIIndex lists input devices that fill an ACPI index without
// a non-negative integer. A device that omits index, and a guest with no
// input device, are not marked. A known alias does not count as the ACPI
// index. An index on a nested child, or on another device, is not this
// value. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as an unusable ACPI index. The result never changes
// the device and never returns the index.
func inputsWithoutACPIIndex(domainXML string) []missingInputACPIIndex {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Inputs []struct {
				Type string `xml:"type,attr"`
				ACPI *struct {
					Index *string `xml:"index,attr"`
				} `xml:"acpi"`
			} `xml:"input"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingInputACPIIndex
	for _, input := range domain.Devices.Inputs {
		if input.ACPI == nil || input.ACPI.Index == nil || nonNegativeIntegerAttr(input.ACPI.Index) {
			continue
		}
		out = append(out, missingInputACPIIndex{Type: strings.TrimSpace(input.Type)})
	}
	return out
}
