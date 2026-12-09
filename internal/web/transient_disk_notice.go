package web

import (
	"encoding/xml"
	"strings"
)

// transientDisk is a data disk whose changes are discarded when the guest
// stops. A blank or non-yes value is not transient. The snapshot policy is a
// separate notice and does not fill this one. The notice only names the disk
// and never changes it.
type transientDisk struct {
	Target string
	Source string
}

// transientDisks lists data disks whose transient attribute is yes. Optical
// disks are not included. A missing attribute, a blank value, and any value
// other than yes are not marked. A definition that cannot be parsed, and a
// guest with no data disk, are not marked. The result never changes a disk.
func transientDisks(domainXML string) []transientDisk {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Disks []struct {
				Device    string `xml:"device,attr"`
				Transient string `xml:"transient,attr"`
				Source    struct {
					File string `xml:"file,attr"`
					Dev  string `xml:"dev,attr"`
					Name string `xml:"name,attr"`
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
	var out []transientDisk
	for _, disk := range domain.Devices.Disks {
		if strings.EqualFold(strings.TrimSpace(disk.Device), "cdrom") {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(disk.Transient), "yes") {
			continue
		}
		source := strings.TrimSpace(disk.Source.File)
		if source == "" {
			source = strings.TrimSpace(disk.Source.Dev)
		}
		if source == "" {
			source = strings.TrimSpace(disk.Source.Name)
		}
		out = append(out, transientDisk{Target: strings.TrimSpace(disk.Target.Dev), Source: source})
	}
	return out
}
