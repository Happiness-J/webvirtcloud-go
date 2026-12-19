package web

import (
	"encoding/xml"
	"strings"
)

// invalidHPTResizing reports that a readable features hpt element names
// resizing, but the value is empty or not enabled, disabled, or required.
// An omitted hpt element, and an hpt element that omits resizing, are not
// marked. The maximum page size is separate and does not fill this one.
// The notice never shows the value and never changes the feature.
func invalidHPTResizing(domainXML string) bool {
	if strings.TrimSpace(domainXML) == "" {
		return false
	}
	var domain struct {
		Features struct {
			HPT *struct {
				Resizing *string `xml:"resizing,attr"`
			} `xml:"hpt"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return false
	}
	if domain.Features.HPT == nil || domain.Features.HPT.Resizing == nil {
		return false
	}
	switch strings.TrimSpace(*domain.Features.HPT.Resizing) {
	case "enabled", "disabled", "required":
		return false
	default:
		return true
	}
}
