package web

import (
	"encoding/xml"
	"strings"
)

// missingHAP reports that a readable definition does not turn the hap feature
// on. Left unset, nested paging can stay off even when IOMMU, APIC, and
// address translation are already present. A missing features element, or a
// hap feature that is absent, off, or not written as on, is marked. A
// definition that cannot be parsed is not marked, so a lookup failure is not
// shown as a disabled feature. The result never changes features and is
// independent of whether IOMMU is present.
func missingHAP(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			HAP *struct {
				State string `xml:"state,attr"`
			} `xml:"hap"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.HAP == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.HAP.State)) != "on"
}
