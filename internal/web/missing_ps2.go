package web

import (
	"encoding/xml"
	"strings"
)

// missingPS2 reports that a readable definition does not turn the ps2 feature
// on. Left unset, the guest can still lack a PS/2 controller for the keyboard
// and mouse. A missing features element, or a ps2 feature that is absent or
// not written as on, is marked. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as a disabled feature. The result
// never changes features and is independent of whether a USB tablet pointer
// is present.
func missingPS2(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			PS2 *struct {
				State string `xml:"state,attr"`
			} `xml:"ps2"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.PS2 == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.PS2.State)) != "on"
}
