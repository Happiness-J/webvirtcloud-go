package web

import (
	"encoding/xml"
	"strings"
)

// missingPAE reports that a readable definition does not enable the PAE
// feature. Without it, a 32-bit guest cannot address more than 4 GiB of
// memory. A missing features element, or a PAE feature that is absent or
// not on, is marked. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as a disabled feature. The result never
// changes features.
func missingPAE(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			PAE *struct {
				State string `xml:"state,attr"`
			} `xml:"pae"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.PAE == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.PAE.State)) != "on"
}
