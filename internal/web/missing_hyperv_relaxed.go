package web

import (
	"encoding/xml"
	"strings"
)

// missingHyperVRelaxed reports that a readable definition does not turn the
// Hyper-V relaxed timer on. Left unset, the guest keeps strict timing while
// the host is busy. A missing features element, or a hyperv relaxed feature
// that is absent, off, or not written as on, is marked. A definition that
// cannot be parsed is not marked, so a lookup failure is not shown as a
// disabled feature. The result never changes features and is independent of
// hypervclock, vapic, and spinlocks.
func missingHyperVRelaxed(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			HyperV *struct {
				Relaxed *struct {
					State string `xml:"state,attr"`
				} `xml:"relaxed"`
			} `xml:"hyperv"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.HyperV == nil || parsed.Features.HyperV.Relaxed == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.HyperV.Relaxed.State)) != "on"
}
