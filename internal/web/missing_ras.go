package web

import (
	"encoding/xml"
	"strings"
)

// missingRAS reports that a readable definition does not turn the ras feature
// on. Left unset, hardware errors stay outside the guest. A missing features
// element, or a ras feature that is absent or not written as on, is marked.
// A definition that cannot be parsed is not marked, so a lookup failure is
// not shown as a disabled feature. The result never changes features and is
// independent of whether vmcoreinfo is enabled.
func missingRAS(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			RAS *struct {
				State string `xml:"state,attr"`
			} `xml:"ras"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.RAS == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.RAS.State)) != "on"
}
