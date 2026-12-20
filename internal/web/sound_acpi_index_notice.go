package web

import (
	"encoding/xml"
	"strings"
)

// missingSoundACPIIndex is a sound device whose ACPI index attribute is
// present but empty or not a non-negative integer. The sound device then has
// no usable ACPI index. A sound device that omits index is not marked. The
// sound model notice is separate and is not consulted here. The notice only
// names the model and never changes the sound device.
type missingSoundACPIIndex struct {
	Model string
}

// soundsWithoutACPIIndex lists sound devices that fill an ACPI index without
// a non-negative integer. A sound device that omits index, and a guest with
// no sound element, are not marked. A known model does not count as the ACPI
// index. An index on a nested child, or on another device, is not this value.
// A definition that cannot be parsed is not marked, so a lookup failure is
// not shown as an unusable ACPI index. The result never changes the sound
// device.
func soundsWithoutACPIIndex(domainXML string) []missingSoundACPIIndex {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Sounds []struct {
				Model string `xml:"model,attr"`
				ACPI  *struct {
					Index *string `xml:"index,attr"`
				} `xml:"acpi"`
			} `xml:"sound"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingSoundACPIIndex
	for _, sound := range domain.Devices.Sounds {
		if sound.ACPI == nil || sound.ACPI.Index == nil || nonNegativeIntegerAttr(sound.ACPI.Index) {
			continue
		}
		out = append(out, missingSoundACPIIndex{Model: strings.TrimSpace(sound.Model)})
	}
	return out
}
