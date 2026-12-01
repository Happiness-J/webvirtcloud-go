package web

import (
	"encoding/xml"
	"strings"
)

// missingHyperVSpinlocksRetries reports that a readable definition turns the
// Hyper-V spinlock enlightenment on but does not write a retries count. Left
// unset, the guest keeps the default spin count. A spinlocks feature that is
// absent or not written as on is not marked, so this stays distinct from
// whether spinlocks themselves are enabled. A definition that cannot be parsed
// is not marked, so a lookup failure is not shown as a missing count. The
// result never changes features.
func missingHyperVSpinlocksRetries(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			HyperV *struct {
				Spinlocks *struct {
					State   string `xml:"state,attr"`
					Retries string `xml:"retries,attr"`
				} `xml:"spinlocks"`
			} `xml:"hyperv"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.HyperV == nil || parsed.Features.HyperV.Spinlocks == nil {
		return false
	}
	if strings.ToLower(strings.TrimSpace(parsed.Features.HyperV.Spinlocks.State)) != "on" {
		return false
	}
	return strings.TrimSpace(parsed.Features.HyperV.Spinlocks.Retries) == ""
}
