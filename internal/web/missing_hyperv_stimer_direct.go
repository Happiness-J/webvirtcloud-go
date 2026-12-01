package web

import (
	"encoding/xml"
	"strings"
)

// missingHyperVStimerDirect reports that a readable definition does not turn
// Hyper-V synthetic timer direct mode on. Left unset, timer messages still
// travel through the synthetic interrupt controller. A missing features
// element, or a hyperv stimer feature whose direct attribute is absent, off,
// or not written as on, is marked. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as a disabled mode. The result
// never changes features and is independent of whether hyperv stimer itself
// is written as on.
func missingHyperVStimerDirect(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			HyperV *struct {
				Stimer *struct {
					Direct string `xml:"direct,attr"`
				} `xml:"stimer"`
			} `xml:"hyperv"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.HyperV == nil || parsed.Features.HyperV.Stimer == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.HyperV.Stimer.Direct)) != "on"
}
