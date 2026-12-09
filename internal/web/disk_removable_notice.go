package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskRemovable is a data disk whose removable attribute is not on or
// off. The guest then uses the default decision for ejecting media. The
// device kind and target are separate notices and do not fill this one. The
// notice only names the disk and never changes it.
type missingDiskRemovable struct {
	Target string
	Source string
}

// disksWithoutRemovable lists data disks whose target removable attribute is
// not on or off. Optical disks are not included. A known device kind or
// target does not count as the removable setting. A definition that cannot
// be parsed, and a guest with no data disk, are not marked. The result never
// changes a disk.
func disksWithoutRemovable(domainXML string) []missingDiskRemovable {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Source struct {
					File string `xml:"file,attr"`
					Dev  string `xml:"dev,attr"`
					Name string `xml:"name,attr"`
				} `xml:"source"`
				Target struct {
					Dev       string `xml:"dev,attr"`
					Removable string `xml:"removable,attr"`
				} `xml:"target"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingDiskRemovable
	for _, disk := range domain.Devices.Disks {
		if strings.EqualFold(strings.TrimSpace(disk.Device), "cdrom") {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(disk.Target.Removable)) {
		case "on", "off":
			continue
		}
		source := strings.TrimSpace(disk.Source.File)
		if source == "" {
			source = strings.TrimSpace(disk.Source.Dev)
		}
		if source == "" {
			source = strings.TrimSpace(disk.Source.Name)
		}
		out = append(out, missingDiskRemovable{Target: strings.TrimSpace(disk.Target.Dev), Source: source})
	}
	return out
}
