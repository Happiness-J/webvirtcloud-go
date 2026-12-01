package web

import (
	"encoding/xml"
	"strings"
)

// missingHyperVSynic reports that a readable definition does not turn the
// Hyper-V synthetic interrupt controller on. Left unset, Hyper-V timers and
// IPIs stay on the emulated path. A missing features element, or a hyperv
// synic feature that is absent, off, or not written as on, is marked. A
// definition that cannot be parsed is not marked, so a lookup failure is not
// shown as a disabled feature. The result never changes features and is
// independent of Hyper-V relaxed, vapic, and spinlocks.
func missingHyperVSynic(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			HyperV *struct {
				Synic *struct {
					State string `xml:"state,attr"`
				} `xml:"synic"`
			} `xml:"hyperv"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.HyperV == nil || parsed.Features.HyperV.Synic == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.HyperV.Synic.State)) != "on"
}
