package web

import (
	"encoding/xml"
	"strings"
)

// missingHyperVFrequencies reports that a readable definition does not turn the
// Hyper-V frequency enlightenment on. Left unset, the guest still probes the
// clock frequency itself. A missing features element, or a hyperv frequencies
// feature that is absent, off, or not written as on, is marked. A definition
// that cannot be parsed is not marked, so a lookup failure is not shown as a
// disabled feature. The result never changes features and is independent of
// the hypervclock timer and of Hyper-V stimer, synic, relaxed, vapic,
// spinlocks, vpindex, tlbflush, and ipi.
func missingHyperVFrequencies(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			HyperV *struct {
				Frequencies *struct {
					State string `xml:"state,attr"`
				} `xml:"frequencies"`
			} `xml:"hyperv"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.HyperV == nil || parsed.Features.HyperV.Frequencies == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.HyperV.Frequencies.State)) != "on"
}
