package web

import (
	"encoding/xml"
	"strings"
)

// missingHyperVSpinlocks reports that a readable definition does not turn the
// Hyper-V spinlock enlightenment on. Left unset, the guest keeps spinning on
// contended locks. A missing features element, or a hyperv spinlocks feature that is
// absent, off, or not written as on, is marked. A definition that cannot be
// parsed is not marked, so a lookup failure is not shown as a disabled
// feature. The result never changes features and is independent of the
// Hyper-V relaxed timer and virtual APIC assist.
func missingHyperVSpinlocks(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			HyperV *struct {
				Spinlocks *struct {
					State string `xml:"state,attr"`
				} `xml:"spinlocks"`
			} `xml:"hyperv"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.HyperV == nil || parsed.Features.HyperV.Spinlocks == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.HyperV.Spinlocks.State)) != "on"
}
