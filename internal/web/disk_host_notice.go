package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskHost is a network data disk whose source does not name a host.
// The disk then has no storage host. The network protocol notice is separate
// and does not fill this one. The notice only names the disk and never
// changes it.
type missingDiskHost struct {
	Target string
	Source string
}

// disksWithoutHost lists network data disks that do not fill a source host
// name. A host element with a blank name does not count. Other sources and
// optical devices are skipped. A known protocol does not count as a host. A
// definition that cannot be parsed, and a guest with no network data disk,
// are not marked. The result never changes a disk.
func disksWithoutHost(domainXML string) []missingDiskHost {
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
						Name string `xml:"name,attr"`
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
	var out []missingDiskHost
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "disk" || !strings.EqualFold(strings.TrimSpace(disk.Type), "network") {
			continue
		}
		named := false
		for _, host := range disk.Source.Hosts {
			if strings.TrimSpace(host.Name) != "" {
				named = true
				break
			}
		}
		if named {
			continue
		}
		out = append(out, missingDiskHost{
			Target: strings.TrimSpace(disk.Target.Dev),
			Source: strings.TrimSpace(disk.Source.Name),
		})
	}
	return out
}
