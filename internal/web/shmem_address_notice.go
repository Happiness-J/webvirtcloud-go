package web

import (
	"encoding/xml"
	"strings"
)

// missingShmemAddress is a shared-memory device that does not fill address
// type. Shared memory then has no recognizable address. The name notice is
// separate and does not fill this one. A filled address, including an
// unknown type, is not marked. The notice only names the region and never
// changes the device.
type missingShmemAddress struct {
	Name string
}

// shmemsWithoutAddress lists shared-memory devices that do not fill address
// type. A known name does not count as an address. A definition that cannot
// be parsed, and a guest with no shared memory, are not marked. The result
// never changes the device.
func shmemsWithoutAddress(domainXML string) []missingShmemAddress {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Shmems []struct {
				Name    string `xml:"name,attr"`
				Address struct {
					Type string `xml:"type,attr"`
				} `xml:"address"`
			} `xml:"shmem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingShmemAddress
	for _, shmem := range domain.Devices.Shmems {
		if strings.TrimSpace(shmem.Address.Type) != "" {
			continue
		}
		out = append(out, missingShmemAddress{Name: strings.TrimSpace(shmem.Name)})
	}
	return out
}
