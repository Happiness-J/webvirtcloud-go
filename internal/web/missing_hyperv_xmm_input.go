package web

import (
	"encoding/xml"
	"strings"
)

// missingHyperVXMMInput reports that a readable definition does not turn
// Hyper-V XMM hypercall input on. Left unset, hypercalls still cannot pass
// arguments in XMM registers. A missing features element, or a hyperv
// xmm_input feature that is absent, off, or not written as on, is marked.
// A definition that cannot be parsed is not marked, so a lookup failure is
// not shown as a disabled feature. The result never changes features and is
// independent of Hyper-V inter-processor interrupts.
func missingHyperVXMMInput(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			HyperV *struct {
				XMMInput *struct {
					State string `xml:"state,attr"`
				} `xml:"xmm_input"`
			} `xml:"hyperv"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.HyperV == nil || parsed.Features.HyperV.XMMInput == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.HyperV.XMMInput.State)) != "on"
}
