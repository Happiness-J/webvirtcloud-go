package web

import (
	"encoding/xml"
	"strings"
)

// missingShmemACPINodeSet is a shared-memory device whose ACPI nodeset
// attribute is present but empty or not a CPU set. Shared memory then has no
// usable ACPI node set. A device that omits nodeset is not marked. The ACPI
// index notice is separate and is not consulted here. The notice only names
// the region, never shows the node set, and never changes the device.
type missingShmemACPINodeSet struct {
	Name string
}

// shmemsWithoutACPINodeSet lists shared-memory devices that fill an ACPI
// nodeset without a CPU set. A device that omits nodeset, and a guest with
// no shared memory, are not marked. A known ACPI index does not count as the
// node set. A nodeset on a nested child, or on another device, is not this
// value. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as an unusable ACPI node set. The result never changes
// the device and never returns the node set.
func shmemsWithoutACPINodeSet(domainXML string) []missingShmemACPINodeSet {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Shmems []struct {
				Name string `xml:"name,attr"`
				ACPI *struct {
					NodeSet *string `xml:"nodeset,attr"`
				} `xml:"acpi"`
			} `xml:"shmem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingShmemACPINodeSet
	for _, shmem := range domain.Devices.Shmems {
		if shmem.ACPI == nil || shmem.ACPI.NodeSet == nil || knownCPUSet(*shmem.ACPI.NodeSet) {
			continue
		}
		out = append(out, missingShmemACPINodeSet{Name: strings.TrimSpace(shmem.Name)})
	}
	return out
}
