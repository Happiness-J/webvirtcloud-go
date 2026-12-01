package web

import (
	"encoding/xml"
	"strings"
)

// missingHyperVStimer reports that a readable definition does not turn the
// Hyper-V reference-counter timer on. Left unset, the guest keeps using a
// periodic clock. A missing features element, or a hyperv stimer feature that
// is absent, off, or not written as on, is marked. A definition that cannot
// be parsed is not marked, so a lookup failure is not shown as a disabled
// feature. The result never changes features and is independent of Hyper-V
// synic, relaxed, vapic, spinlocks, and the hypervclock timer.
func missingHyperVStimer(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			HyperV *struct {
				Stimer *struct {
					State string `xml:"state,attr"`
				} `xml:"stimer"`
			} `xml:"hyperv"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.HyperV == nil || parsed.Features.HyperV.Stimer == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.HyperV.Stimer.State)) != "on"
}
