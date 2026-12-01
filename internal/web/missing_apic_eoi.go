package web

import (
	"encoding/xml"
	"strings"
)

// missingAPICEOI reports that a readable definition turns APIC on but does
// not write the end-of-interrupt shortcut as on. Left unset, interrupt
// completion still takes the full path. An APIC feature that is absent or
// not written as on is not marked, so this stays distinct from whether APIC
// itself is enabled. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as a missing shortcut. The result never
// changes features.
func missingAPICEOI(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			APIC *struct {
				State string `xml:"state,attr"`
				EOI   string `xml:"eoi,attr"`
			} `xml:"apic"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.APIC == nil {
		return false
	}
	if strings.ToLower(strings.TrimSpace(parsed.Features.APIC.State)) != "on" {
		return false
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.APIC.EOI)) != "on"
}
