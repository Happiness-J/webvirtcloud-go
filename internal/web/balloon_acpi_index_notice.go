package web

import (
	"encoding/xml"
	"strings"
)

// missingBalloonACPIIndex is a memory balloon whose ACPI index attribute is
// present but empty or not a non-negative integer. The balloon then has no
// usable ACPI index. A balloon that omits index is not marked. The balloon
// model notice is separate and is not consulted here. The notice only names
// the model, never shows the index, and never changes the balloon.
type missingBalloonACPIIndex struct {
	Model string
}

// balloonsWithoutACPIIndex lists memory balloons that fill an ACPI index
// without a non-negative integer. A balloon that omits index, and a guest
// with no memory balloon element, are not marked. A known model does not
// count as the ACPI index. An index on a nested child, or on another device,
// is not this value. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an unusable ACPI index. The result never
// changes the balloon and never returns the index.
func balloonsWithoutACPIIndex(domainXML string) []missingBalloonACPIIndex {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Balloons []struct {
				Model string `xml:"model,attr"`
				ACPI  *struct {
					Index *string `xml:"index,attr"`
				} `xml:"acpi"`
			} `xml:"memballoon"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingBalloonACPIIndex
	for _, balloon := range domain.Devices.Balloons {
		if balloon.ACPI == nil || balloon.ACPI.Index == nil || nonNegativeIntegerAttr(balloon.ACPI.Index) {
			continue
		}
		out = append(out, missingBalloonACPIIndex{Model: strings.TrimSpace(balloon.Model)})
	}
	return out
}
