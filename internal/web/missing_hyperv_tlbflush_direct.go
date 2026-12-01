package web

import (
	"encoding/xml"
	"strings"
)

// missingHyperVTLBFlushDirect reports that a readable definition does not turn
// Hyper-V TLB flush direct mode on. Left unset, cross-vCPU page-table flushes
// still travel through a hypercall. A missing features element, or a hyperv
// tlbflush feature whose direct attribute is absent, off, or not written as
// on, is marked. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as a disabled mode. The result never changes
// features and is independent of whether hyperv tlbflush itself is written
// as on.
func missingHyperVTLBFlushDirect(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			HyperV *struct {
				TLBFlush *struct {
					Direct string `xml:"direct,attr"`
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
	return strings.ToLower(strings.TrimSpace(parsed.Features.HyperV.TLBFlush.Direct)) != "on"
}
