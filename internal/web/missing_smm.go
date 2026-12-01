package web

import (
	"encoding/xml"
	"strings"
)

// missingSMM reports that a readable definition does not enable the SMM
// feature. Without it the firmware cannot enter System Management Mode.
// A missing features element, or an SMM feature that is absent or not on,
// is marked. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as a disabled feature. The result never changes features
// and is independent of the secure-boot loader flag.
func missingSMM(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			SMM *struct {
				State string `xml:"state,attr"`
			} `xml:"smm"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.SMM == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.SMM.State)) != "on"
}
