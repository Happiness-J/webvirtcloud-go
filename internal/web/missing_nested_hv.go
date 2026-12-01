package web

import (
	"encoding/xml"
	"strings"
)

// missingNestedHV reports that a readable definition does not turn nested-hv
// on. Without that feature, the guest cannot run its own virtual machines.
// A missing features element, or a nested-hv feature that is absent, off, or
// not written as on, is marked. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as a disabled feature. The result
// never changes features and is independent of Hyper-V evmcs and hap.
func missingNestedHV(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			NestedHV *struct {
				State string `xml:"state,attr"`
			} `xml:"nested-hv"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.NestedHV == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.NestedHV.State)) != "on"
}
