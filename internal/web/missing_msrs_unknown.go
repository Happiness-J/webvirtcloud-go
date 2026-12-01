package web

import (
	"encoding/xml"
	"strings"
)

// missingMSRsUnknown reports that a readable definition does not set the
// msrs unknown policy to fault. Left unset, a guest read of an unknown model
// specific register keeps the default handling. A missing features element,
// or an msrs feature whose unknown attribute is absent or not written as
// fault, is marked. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an unset policy. The result never changes
// features and is independent of whether vmcoreinfo is enabled.
func missingMSRsUnknown(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			MSRs *struct {
				Unknown string `xml:"unknown,attr"`
			} `xml:"msrs"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.MSRs == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.MSRs.Unknown)) != "fault"
}
