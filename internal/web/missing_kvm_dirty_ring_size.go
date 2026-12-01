package web

import (
	"encoding/xml"
	"strings"
)

// missingKVMDirtyRingSize reports that a readable definition turns the KVM
// dirty-ring feature on but does not write a size. Left unset, the ring keeps
// the default length. A dirty-ring feature that is absent or not written as
// on is not marked, so this stays distinct from whether dirty-ring itself is
// enabled. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as a missing size. The result never changes features.
func missingKVMDirtyRingSize(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			KVM *struct {
				DirtyRing *struct {
					State string `xml:"state,attr"`
					Size  string `xml:"size,attr"`
				} `xml:"dirty-ring"`
			} `xml:"kvm"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.KVM == nil || parsed.Features.KVM.DirtyRing == nil {
		return false
	}
	if strings.ToLower(strings.TrimSpace(parsed.Features.KVM.DirtyRing.State)) != "on" {
		return false
	}
	return strings.TrimSpace(parsed.Features.KVM.DirtyRing.Size) == ""
}
