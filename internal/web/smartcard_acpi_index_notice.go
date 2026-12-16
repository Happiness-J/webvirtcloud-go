package web

import (
	"encoding/xml"
	"strings"
)

// missingSmartcardACPIIndex is a smartcard whose ACPI index attribute is
// present but empty or not a non-negative integer. The card then has no
// usable ACPI index. A card that omits index is not marked. The smartcard
// mode notice is separate and is not consulted here. The notice only names
// the mode, never shows the index, and never changes the device.
type missingSmartcardACPIIndex struct {
	Mode string
}

// smartcardsWithoutACPIIndex lists smartcards that fill an ACPI index without
// a non-negative integer. A card that omits index, and a guest with no
// smartcard, are not marked. A known mode does not count as the ACPI index.
// An index on a nested child, or on another device, is not this value. A
// definition that cannot be parsed is not marked, so a lookup failure is not
// shown as an unusable ACPI index. The result never changes the device and
// never returns the index.
func smartcardsWithoutACPIIndex(domainXML string) []missingSmartcardACPIIndex {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Smartcards []struct {
				Mode string `xml:"mode,attr"`
				ACPI *struct {
					Index *string `xml:"index,attr"`
				} `xml:"acpi"`
			} `xml:"smartcard"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingSmartcardACPIIndex
	for _, card := range domain.Devices.Smartcards {
		if card.ACPI == nil || card.ACPI.Index == nil || nonNegativeIntegerAttr(card.ACPI.Index) {
			continue
		}
		out = append(out, missingSmartcardACPIIndex{Mode: strings.TrimSpace(card.Mode)})
	}
	return out
}
