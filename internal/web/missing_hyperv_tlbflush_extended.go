package web

import (
	"encoding/xml"
	"strings"
)

// missingHyperVTLBFlushExtended reports that a readable definition does not turn
// the Hyper-V TLB flush extended mode on. Left unset, flushes still cover only the local processor. A missing features element, or a hyperv
// tlbflush feature whose extended attribute is absent, off, or not written as
// on, is marked. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as a disabled extended mode. The result never changes
// features and is independent of whether hyperv tlbflush itself is on and whether its direct mode is on.
func missingHyperVTLBFlushExtended(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			HyperV *struct {
				TLBFlush *struct {
					Extended string `xml:"extended,attr"`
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
	return strings.ToLower(strings.TrimSpace(parsed.Features.HyperV.TLBFlush.Extended)) != "on"
}
