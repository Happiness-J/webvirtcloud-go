package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskAuth is a network data disk whose auth element does not name a
// user. The disk then has no authentication user. The network protocol
// notice is separate and does not fill this one. The notice only names the
// disk and never changes it.
type missingDiskAuth struct {
	Target string
	Source string
}

// disksWithoutAuth lists network data disks that do not fill auth username.
// Other sources and optical devices are skipped. A known protocol does not
// count as an authentication user. A definition that cannot be parsed, and a
// guest with no network data disk, are not marked. The result never changes
// a disk.
func disksWithoutAuth(domainXML string) []missingDiskAuth {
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
	var out []missingDiskAuth
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "disk" || !strings.EqualFold(strings.TrimSpace(disk.Type), "network") {
			continue
		}
		if strings.TrimSpace(disk.Auth.Username) != "" {
			continue
		}
		out = append(out, missingDiskAuth{
			Target: strings.TrimSpace(disk.Target.Dev),
			Source: strings.TrimSpace(disk.Source.Name),
		})
	}
	return out
}
