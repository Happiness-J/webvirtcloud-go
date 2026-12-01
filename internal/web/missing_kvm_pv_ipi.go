package web

import (
	"encoding/xml"
	"strings"
)

// missingKVMPvIPI reports that a readable definition does not turn the
// KVM pv-ipi feature on. Left unset, inter-vCPU interrupts still take the
// full exit path. A missing features element, or a kvm pv-ipi feature that
// is absent, off, or not written as on, is marked. A definition that cannot
// be parsed is not marked, so a lookup failure is not shown as a disabled
// feature. The result never changes features and is independent of whether
// Hyper-V IPI is on.
func missingKVMPvIPI(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			KVM *struct {
				PvIPI *struct {
					State string `xml:"state,attr"`
				} `xml:"pv-ipi"`
			} `xml:"kvm"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.KVM == nil || parsed.Features.KVM.PvIPI == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.KVM.PvIPI.State)) != "on"
}
