package web

import (
	"encoding/xml"
	"strings"
)

// missingHyperVReenlightenment reports that a readable definition does not turn
// Hyper-V reenlightenment on. Left unset, the guest clock keeps the previous
// enlightenment after the host migrates. A missing features element, or a
// hyperv reenlightenment feature that is absent, off, or not written as on, is
// marked. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as a disabled feature. The result never changes
// features and is independent of Hyper-V relaxed timing, synic, runtime,
// frequencies, stimer, ipi, tlbflush, vapic, vpindex, spinlocks, reset, and
// vendor_id.
func missingHyperVReenlightenment(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			HyperV *struct {
				Reenlightenment *struct {
					State string `xml:"state,attr"`
				} `xml:"reenlightenment"`
			} `xml:"hyperv"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.HyperV == nil || parsed.Features.HyperV.Reenlightenment == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.HyperV.Reenlightenment.State)) != "on"
}
