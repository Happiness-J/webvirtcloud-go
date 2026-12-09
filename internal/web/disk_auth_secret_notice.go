package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskAuthSecret is a network data disk that has an auth element but
// does not name the secret used to authenticate. The username notice is
// separate and does not fill this one. A disk without an auth element is
// not marked. The notice only names the disk and never changes it.
type missingDiskAuthSecret struct {
	Target string
	Source string
}

// disksWithoutAuthSecret lists network data disks that have an auth element
// but do not fill secret type or uuid. A disk without auth is not marked.
// Other sources and optical devices are skipped. A username or auth type
// does not count as the secret. A definition that cannot be parsed, and a
// guest with no authenticated network data disk, are not marked. The result
// never changes a disk.
func disksWithoutAuthSecret(domainXML string) []missingDiskAuthSecret {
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
				Auth *struct {
					Username string `xml:"username,attr"`
					Type     string `xml:"type,attr"`
					Secret   struct {
						Type string `xml:"type,attr"`
						UUID string `xml:"uuid,attr"`
					} `xml:"secret"`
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
	var out []missingDiskAuthSecret
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "disk" || !strings.EqualFold(strings.TrimSpace(disk.Type), "network") || disk.Auth == nil {
			continue
		}
		if strings.TrimSpace(disk.Auth.Secret.Type) != "" || strings.TrimSpace(disk.Auth.Secret.UUID) != "" {
			continue
		}
		out = append(out, missingDiskAuthSecret{
			Target: strings.TrimSpace(disk.Target.Dev),
			Source: strings.TrimSpace(disk.Source.Name),
		})
	}
	return out
}
