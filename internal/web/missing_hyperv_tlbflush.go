package web

import (
	"encoding/xml"
	"strings"
)

// missingHyperVTLBFlush reports that a readable definition does not turn the
// Hyper-V TLB flush enlightenment on. Left unset, cross-vCPU page-table
// flushes still exit to the host. A missing features element, or a hyperv
// tlbflush feature that is absent, off, or not written as on, is marked. A
// definition that cannot be parsed is not marked, so a lookup failure is not
// shown as a disabled feature. The result never changes features and is
// independent of Hyper-V vapic, synic, stimer, vpindex, relaxed, and spinlocks,
// and of CPU mode, feature check, and migration check.
func missingHyperVTLBFlush(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			HyperV *struct {
				TLBFlush *struct {
					State string `xml:"state,attr"`
				} `xml:"tlbflush"`
			} `xml:"hyperv"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.HyperV == nil || parsed.Features.HyperV.TLBFlush == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.HyperV.TLBFlush.State)) != "on"
}
