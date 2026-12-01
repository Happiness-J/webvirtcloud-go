package web

import (
	"encoding/xml"
	"strings"
)

// openVMPort reports that a readable definition does not turn the VMware
// hypervisor port off. Left unset, QEMU keeps the virtual machine port
// available by default. A missing features element, or a vmport feature that
// is absent or not off, is marked. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as an open port. The result never
// changes features and is independent of the SMM flag.
func openVMPort(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			VMPort *struct {
				State string `xml:"state,attr"`
			} `xml:"vmport"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.VMPort == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.VMPort.State)) != "off"
}
