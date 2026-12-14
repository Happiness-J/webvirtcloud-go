package web

import (
	"encoding/xml"
	"strings"
)

// missingShmemMSISwitch is a shared-memory device whose MSI element is
// present but whose text is empty or not on or off. The region then has no
// usable MSI switch. A device that omits the MSI element is not marked.
// The MSI event-file-descriptor notice is separate and is not consulted
// here. The notice only names the region and never changes shared memory.
type missingShmemMSISwitch struct {
	Name string
}

// shmemsWithoutMSISwitch lists shared-memory devices that include an MSI
// element without on or off as its text. A device that omits the element,
// and a guest with no shared memory, are not marked. An ioeventfd value
// does not count as the switch. An MSI element on a nested child, or on
// another device, is not this value. A definition that cannot be parsed is
// not marked, so a lookup failure is not shown as an unusable switch. The
// result never changes shared memory and never returns the element text.
func shmemsWithoutMSISwitch(domainXML string) []missingShmemMSISwitch {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Shmems []struct {
				Name string `xml:"name,attr"`
				MSI  *struct {
					Value string `xml:",chardata"`
				} `xml:"msi"`
			} `xml:"shmem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingShmemMSISwitch
	for _, shmem := range domain.Devices.Shmems {
		if shmem.MSI == nil || onOffAttribute(&shmem.MSI.Value) {
			continue
		}
		out = append(out, missingShmemMSISwitch{Name: strings.TrimSpace(shmem.Name)})
	}
	return out
}
