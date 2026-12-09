package web

import (
	"encoding/xml"
	"strings"
)

// missingHostdevAlias is a host device that does not name an alias. The
// device then has no stable name. The type notice is separate and does not
// fill this one. The notice only names the device and never changes it.
type missingHostdevAlias struct {
	Type string
}

// hostdevsWithoutAlias lists host devices that already exist but do not fill
// alias name. A known type or driver does not count as the alias. A
// definition that cannot be parsed, and a guest with no host device, are not
// marked. The result never changes the device.
func hostdevsWithoutAlias(domainXML string) []missingHostdevAlias {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			HostDevs []struct {
				Type  string `xml:"type,attr"`
				Alias struct {
					Name string `xml:"name,attr"`
				} `xml:"alias"`
			} `xml:"hostdev"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingHostdevAlias
	for _, hostdev := range domain.Devices.HostDevs {
		if strings.TrimSpace(hostdev.Alias.Name) != "" {
			continue
		}
		out = append(out, missingHostdevAlias{Type: strings.TrimSpace(hostdev.Type)})
	}
	return out
}
