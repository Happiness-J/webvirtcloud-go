package web

import (
	"encoding/xml"
	"strings"
)

// missingKVMHintDedicated reports that a readable definition does not turn the
// KVM hint-dedicated feature on. Left unset, the host still schedules this
// guest as if its vCPUs were shared. A missing features element, or a kvm
// hint-dedicated feature that is absent, off, or not written as on, is marked.
// A definition that cannot be parsed is not marked, so a lookup failure is not
// shown as a disabled feature. The result never changes features and is
// independent of whether kvm hidden is on.
func missingKVMHintDedicated(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			KVM *struct {
				HintDedicated *struct {
					State string `xml:"state,attr"`
				} `xml:"hint-dedicated"`
			} `xml:"kvm"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.KVM == nil || parsed.Features.KVM.HintDedicated == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.KVM.HintDedicated.State)) != "on"
}
