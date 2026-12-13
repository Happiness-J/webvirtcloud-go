package web

import (
	"encoding/xml"
	"strings"
)

// missingShmemMSIIOEventFD is a shared-memory device whose MSI ioeventfd
// attribute is present but empty or not on or off. The region then has no
// usable MSI event-file-descriptor switch. An MSI element that omits
// ioeventfd is not marked. The shared-memory size notice is separate and
// is not consulted here. The notice only names the region and never changes
// shared memory.
type missingShmemMSIIOEventFD struct {
	Name string
}

// shmemsWithoutMSIIOEventFD lists shared-memory devices that fill MSI
// ioeventfd without on or off. A device that omits ioeventfd, and a guest
// with no shared memory, are not marked. A known size does not count as the
// switch. An ioeventfd attribute on a nested child, or on another device, is
// not this value. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an unusable switch. The result never
// changes shared memory and never returns the ioeventfd value.
func shmemsWithoutMSIIOEventFD(domainXML string) []missingShmemMSIIOEventFD {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Shmems []struct {
				Name string `xml:"name,attr"`
				MSI  *struct {
					IOEventFD *string `xml:"ioeventfd,attr"`
				} `xml:"msi"`
			} `xml:"shmem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingShmemMSIIOEventFD
	for _, shmem := range domain.Devices.Shmems {
		if shmem.MSI == nil || shmem.MSI.IOEventFD == nil || onOffAttribute(shmem.MSI.IOEventFD) {
			continue
		}
		out = append(out, missingShmemMSIIOEventFD{Name: strings.TrimSpace(shmem.Name)})
	}
	return out
}
