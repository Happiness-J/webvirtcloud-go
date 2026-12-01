package web

import (
	"encoding/xml"
	"strings"
)

// missingHyperVEVMCS reports that a readable definition does not turn Hyper-V
// enlightened VMCS on. Without that hint, nested guests stay on the software
// path. A missing features element, or a hyperv evmcs feature that is absent,
// off, or not written as on, is marked. A definition that cannot be parsed is
// not marked, so a lookup failure is not shown as a disabled feature. The
// result never changes features and is independent of Hyper-V vapic, relaxed
// timing, synic, runtime, frequencies, stimer, ipi, tlbflush, vpindex,
// spinlocks, reset, reenlightenment, and vendor_id.
func missingHyperVEVMCS(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			HyperV *struct {
				EVMCS *struct {
					State string `xml:"state,attr"`
				} `xml:"evmcs"`
			} `xml:"hyperv"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.HyperV == nil || parsed.Features.HyperV.EVMCS == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.HyperV.EVMCS.State)) != "on"
}
