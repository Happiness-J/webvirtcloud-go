package web

import (
	"encoding/xml"
	"strings"
)

// missingHyperVVendorID reports that a readable definition does not fill in
// the Hyper-V vendor id. Left blank, the guest sees the default vendor id.
// A missing features element, or a hyperv vendor_id that is absent or only
// whitespace, is marked. A definition that cannot be parsed is not marked,
// so a lookup failure is not shown as a blank vendor id. The result never
// changes the vendor id and is independent of Hyper-V relaxed, vapic,
// spinlocks, synic, stimer, vpindex, tlbflush, ipi, and frequencies.
func missingHyperVVendorID(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			HyperV *struct {
				VendorID *struct {
					Value string `xml:"value,attr"`
				} `xml:"vendor_id"`
			} `xml:"hyperv"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.HyperV == nil || parsed.Features.HyperV.VendorID == nil {
		return true
	}
	return strings.TrimSpace(parsed.Features.HyperV.VendorID.Value) == ""
}
