package web

import (
	"encoding/xml"
	"strings"
)

// missingHyperVEMSRBitmap reports that a readable definition does not turn
// the Hyper-V extended MSR bitmap on. Left unset, guest reads and writes of
// model-specific registers still trap one by one. A missing features element,
// or a hyperv emsr_bitmap feature that is absent, off, or not written as on,
// is marked. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as a disabled feature. The result never changes
// features and is independent of Hyper-V nested virtualization, avic, and evmcs.
func missingHyperVEMSRBitmap(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			HyperV *struct {
				EMSRBitmap *struct {
					State string `xml:"state,attr"`
				} `xml:"emsr_bitmap"`
			} `xml:"hyperv"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.HyperV == nil || parsed.Features.HyperV.EMSRBitmap == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.HyperV.EMSRBitmap.State)) != "on"
}
