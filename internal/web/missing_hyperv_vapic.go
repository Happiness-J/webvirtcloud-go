package web

import (
	"encoding/xml"
	"strings"
)

// missingHyperVVapic reports that a readable definition does not turn the
// Hyper-V virtual APIC assist on. Left unset, interrupt exits stay more
// frequent. A missing features element, or a hyperv vapic feature that is
// absent, off, or not written as on, is marked. A definition that cannot be
// parsed is not marked, so a lookup failure is not shown as a disabled
// feature. The result never changes features and is independent of the
// Hyper-V relaxed timer, spinlocks, and APIC.
func missingHyperVVapic(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			HyperV *struct {
				Vapic *struct {
					State string `xml:"state,attr"`
				} `xml:"vapic"`
			} `xml:"hyperv"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.HyperV == nil || parsed.Features.HyperV.Vapic == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.HyperV.Vapic.State)) != "on"
}
