package web

import (
	"encoding/xml"
	"strings"
)

// missingKVMDirtyRing reports that a readable definition does not turn the
// KVM dirty-ring feature on. Left unset, dirty pages still travel through a
// bitmap instead of a ring buffer. A missing features element, or a kvm
// dirty-ring feature that is absent, off, or not written as on, is marked.
// A definition that cannot be parsed is not marked, so a lookup failure is
// not shown as a disabled feature. The result never changes features and is
// independent of whether kvm pv-ipi is on.
func missingKVMDirtyRing(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			KVM *struct {
				DirtyRing *struct {
					State string `xml:"state,attr"`
				} `xml:"dirty-ring"`
			} `xml:"kvm"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.KVM == nil || parsed.Features.KVM.DirtyRing == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.KVM.DirtyRing.State)) != "on"
}
