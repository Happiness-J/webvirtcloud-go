package web

import (
	"encoding/xml"
	"strings"
)

// missingKVMHidden reports that a readable definition does not turn the KVM
// hidden feature on. Left unset, the guest can still see KVM in CPUID. A
// missing features element, or a kvm hidden feature that is absent, off, or
// not written as on, is marked. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as a disabled feature. The result
// never changes features and is independent of whether kvmclock is present.
func missingKVMHidden(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			KVM *struct {
				Hidden *struct {
					State string `xml:"state,attr"`
				} `xml:"hidden"`
			} `xml:"kvm"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.KVM == nil || parsed.Features.KVM.Hidden == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.KVM.Hidden.State)) != "on"
}
