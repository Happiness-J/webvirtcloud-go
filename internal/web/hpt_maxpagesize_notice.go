package web

import (
	"encoding/xml"
	"strings"
)

// invalidHPTMaxPageSize reports that a readable features hpt element names
// maxpagesize, but the value is empty or not a non-negative integer, or the
// unit is empty or not a known capacity unit. An omitted maxpagesize element
// is not marked. Hash page table resizing is separate and does not fill this
// one. The notice never shows the page size and never changes the feature.
func invalidHPTMaxPageSize(domainXML string) bool {
	if strings.TrimSpace(domainXML) == "" {
		return false
	}
	var domain struct {
		Features struct {
			HPT *struct {
				MaxPageSize *struct {
					Unit *string `xml:"unit,attr"`
					Text string  `xml:",chardata"`
				} `xml:"maxpagesize"`
			} `xml:"hpt"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return false
	}
	if domain.Features.HPT == nil || domain.Features.HPT.MaxPageSize == nil {
		return false
	}
	page := domain.Features.HPT.MaxPageSize
	if !nonNegativeIntegerText(page.Text) {
		return true
	}
	return page.Unit == nil || !knownMemoryCapacityUnit(*page.Unit)
}
