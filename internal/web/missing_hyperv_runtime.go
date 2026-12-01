package web

import (
	"encoding/xml"
	"strings"
)

// missingHyperVRuntime reports that a readable definition does not turn the
// Hyper-V synthetic runtime reference on. Left unset, the guest has no
// synthetic runtime clock. A missing features element, or a hyperv runtime
// feature that is absent, off, or not written as on, is marked. A definition
// that cannot be parsed is not marked, so a lookup failure is not shown as a
// disabled feature. The result never changes features and is independent of
// Hyper-V clock, stimer, frequencies, ipi, tlbflush, vapic, synic, vpindex,
// relaxed, spinlocks, reset, and vendor_id.
func missingHyperVRuntime(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			HyperV *struct {
				Runtime *struct {
					State string `xml:"state,attr"`
				} `xml:"runtime"`
			} `xml:"hyperv"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.HyperV == nil || parsed.Features.HyperV.Runtime == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.HyperV.Runtime.State)) != "on"
}
