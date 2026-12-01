package web

import (
	"encoding/xml"
	"strings"
)

// missingVMCoreInfo reports that a readable definition does not turn the
// vmcoreinfo feature on. Left unset, a crash dump cannot learn the guest
// memory layout. A missing features element, or a vmcoreinfo feature that is
// absent, off, or not written as on, is marked. A definition that cannot be
// parsed is not marked, so a lookup failure is not shown as a disabled
// feature. The result never changes features and is independent of whether a
// panic device is present.
func missingVMCoreInfo(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			VMCoreInfo *struct {
				State string `xml:"state,attr"`
			} `xml:"vmcoreinfo"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.VMCoreInfo == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.VMCoreInfo.State)) != "on"
}
