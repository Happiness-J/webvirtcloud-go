package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// missingDiskHostPort is a network data disk that names a host but does not
// give that host a numeric port. An omitted port uses the protocol default
// and is not marked. The host name notice is separate and does not fill this
// one. The notice only names the disk and never changes it.
type missingDiskHostPort struct {
	Target string
	Source string
}

// disksWithoutHostPort lists network data disks that name a source host but
// whose port is present and not a whole number. A host element that omits
// port is not marked. Hosts without a name, other sources, and optical
// devices are skipped. A known host name does not count as a port. A
// definition that cannot be parsed, and a guest with no such disk, are not
// marked. The result never changes a disk.
func disksWithoutHostPort(domainXML string) []missingDiskHostPort {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Disks []struct {
				Type   string `xml:"type,attr"`
				Device string `xml:"device,attr"`
				Source struct {
					Name  string `xml:"name,attr"`
					Hosts []struct {
						Name string  `xml:"name,attr"`
						Port *string `xml:"port,attr"`
					} `xml:"host"`
				} `xml:"source"`
				Target struct {
					Dev string `xml:"dev,attr"`
				} `xml:"target"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingDiskHostPort
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "disk" || !strings.EqualFold(strings.TrimSpace(disk.Type), "network") {
			continue
		}
		invalid := false
		for _, host := range disk.Source.Hosts {
			if strings.TrimSpace(host.Name) == "" || host.Port == nil {
				continue
			}
			value := strings.TrimSpace(*host.Port)
			if value == "" {
				invalid = true
				break
			}
			if _, err := strconv.ParseUint(value, 10, 32); err != nil {
				invalid = true
				break
			}
		}
		if !invalid {
			continue
		}
		out = append(out, missingDiskHostPort{
			Target: strings.TrimSpace(disk.Target.Dev),
			Source: strings.TrimSpace(disk.Source.Name),
		})
	}
	return out
}
