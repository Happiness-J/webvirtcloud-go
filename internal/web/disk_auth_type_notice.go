package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskAuthType is a network data disk whose auth element does not
// name a type. The disk then has no authentication method. The username
// notice is separate and does not fill this one. The notice only names the
// disk and never changes it.
type missingDiskAuthType struct {
	Target string
	Source string
}

// disksWithoutAuthType lists network data disks that do not fill auth type.
// Other sources and optical devices are skipped. A username does not count
// as the authentication type. A definition that cannot be parsed, and a
// guest with no network data disk, are not marked. The result never changes
// a disk.
func disksWithoutAuthType(domainXML string) []missingDiskAuthType {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Disks []struct {
				Type   string `xml:"type,attr"`
				Device string `xml:"device,attr"`
				Source struct {
					Name string `xml:"name,attr"`
				} `xml:"source"`
				Auth struct {
					Username string `xml:"username,attr"`
					Type     string `xml:"type,attr"`
				} `xml:"auth"`
				Target struct {
					Dev string `xml:"dev,attr"`
				} `xml:"target"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingDiskAuthType
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "disk" || !strings.EqualFold(strings.TrimSpace(disk.Type), "network") {
			continue
		}
		if strings.TrimSpace(disk.Auth.Type) != "" {
			continue
		}
		out = append(out, missingDiskAuthType{
			Target: strings.TrimSpace(disk.Target.Dev),
			Source: strings.TrimSpace(disk.Source.Name),
		})
	}
	return out
}
