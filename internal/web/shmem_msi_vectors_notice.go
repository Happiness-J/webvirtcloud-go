package web

import (
	"encoding/xml"
	"strings"
)

// missingShmemMSIVectors is a shared-memory device whose MSI vectors
// attribute is present but empty or not a non-negative integer. The region
// then has no usable MSI vector count. An MSI element that omits vectors is
// not marked. The shared-memory size notice is separate and is not consulted
// here. The notice only names the region and never changes shared memory.
type missingShmemMSIVectors struct {
	Name string
}

// shmemsWithoutMSIVectors lists shared-memory devices that fill MSI vectors
// without a non-negative integer. A device that omits vectors, and a guest
// with no shared memory, are not marked. A known size does not count as the
// count. A vectors attribute on a nested child, or on another device, is not
// this value. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as an unusable count. The result never changes shared
// memory and never returns the vectors value.
func shmemsWithoutMSIVectors(domainXML string) []missingShmemMSIVectors {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Shmems []struct {
				Name string `xml:"name,attr"`
				MSI  *struct {
					Vectors *string `xml:"vectors,attr"`
				} `xml:"msi"`
			} `xml:"shmem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingShmemMSIVectors
	for _, shmem := range domain.Devices.Shmems {
		if shmem.MSI == nil || shmem.MSI.Vectors == nil || nonNegativeIntegerAttr(shmem.MSI.Vectors) {
			continue
		}
		out = append(out, missingShmemMSIVectors{Name: strings.TrimSpace(shmem.Name)})
	}
	return out
}
