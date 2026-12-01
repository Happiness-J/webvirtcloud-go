package web

import (
	"encoding/xml"
	"strings"
)

// missingHyperVReset reports that a readable definition does not turn the
// Hyper-V synthetic reset enlightenment on. Left unset, a guest reset still
// exits to the host. A missing features element, or a hyperv reset feature
// that is absent, off, or not written as on, is marked. A definition that
// cannot be parsed is not marked, so a lookup failure is not shown as a
// disabled feature. The result never changes features and is independent of
// Hyper-V ipi, tlbflush, vapic, synic, stimer, vpindex, relaxed, spinlocks,
// frequencies, and vendor_id.
func missingHyperVReset(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			HyperV *struct {
				Reset *struct {
					State string `xml:"state,attr"`
				} `xml:"reset"`
			} `xml:"hyperv"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.HyperV == nil || parsed.Features.HyperV.Reset == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.HyperV.Reset.State)) != "on"
}
