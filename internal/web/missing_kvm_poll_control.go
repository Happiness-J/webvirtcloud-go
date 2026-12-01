package web

import (
	"encoding/xml"
	"strings"
)

// missingKVMPollControl reports that a readable definition does not turn the
// KVM poll-control feature on. Left unset, the guest cannot pause host polling
// while its vCPUs are idle. A missing features element, or a kvm poll-control
// feature that is absent, off, or not written as on, is marked. A definition
// that cannot be parsed is not marked, so a lookup failure is not shown as a
// disabled feature. The result never changes features and is independent of
// whether kvm hint-dedicated is on.
func missingKVMPollControl(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			KVM *struct {
				PollControl *struct {
					State string `xml:"state,attr"`
				} `xml:"poll-control"`
			} `xml:"kvm"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.KVM == nil || parsed.Features.KVM.PollControl == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.KVM.PollControl.State)) != "on"
}
