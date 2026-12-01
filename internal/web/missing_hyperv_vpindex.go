package web

import (
	"encoding/xml"
	"strings"
)

// missingHyperVVPIndex reports that a readable definition does not turn the
// Hyper-V virtual processor index on. Left unset, the guest cannot identify
// each vCPU. A missing features element, or a hyperv vpindex feature that is
// absent, off, or not written as on, is marked. A definition that cannot be
// parsed is not marked, so a lookup failure is not shown as a disabled
// feature. The result never changes features and is independent of Hyper-V
// synic, vapic, stimer, relaxed, and spinlocks.
func missingHyperVVPIndex(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			HyperV *struct {
				VPIndex *struct {
					State string `xml:"state,attr"`
				} `xml:"vpindex"`
			} `xml:"hyperv"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.HyperV == nil || parsed.Features.HyperV.VPIndex == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.HyperV.VPIndex.State)) != "on"
}
