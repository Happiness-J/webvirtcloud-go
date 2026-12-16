package web

import (
	"encoding/xml"
	"strings"
)

// missingShmemACPIIndex is a shared-memory device whose ACPI index attribute
// is present but empty or not a non-negative integer. Shared memory then has
// no usable ACPI index. A device that omits index is not marked. The
// shared-memory name notice is separate and is not consulted here. The notice
// only names the region, never shows the index, and never changes the device.
type missingShmemACPIIndex struct {
	Name string
}

// shmemsWithoutACPIIndex lists shared-memory devices that fill an ACPI index
// without a non-negative integer. A device that omits index, and a guest
// with no shared memory, are not marked. A known shared-memory name does not
// count as the ACPI index. An index on a nested child, or on another device,
// is not this value. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an unusable ACPI index. The result never
// changes the device and never returns the index.
func shmemsWithoutACPIIndex(domainXML string) []missingShmemACPIIndex {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Shmems []struct {
				Name string `xml:"name,attr"`
				ACPI *struct {
					Index *string `xml:"index,attr"`
				} `xml:"acpi"`
			} `xml:"shmem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingShmemACPIIndex
	for _, shmem := range domain.Devices.Shmems {
		if shmem.ACPI == nil || shmem.ACPI.Index == nil || nonNegativeIntegerAttr(shmem.ACPI.Index) {
			continue
		}
		out = append(out, missingShmemACPIIndex{Name: strings.TrimSpace(shmem.Name)})
	}
	return out
}
