package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskWWN is a data disk that does not name a world wide name.
// The disk then has no globally unique identifier. A serial number is a
// separate notice and does not fill this one. The notice only names the
// disk and never changes it.
type missingDiskWWN struct {
	Target string
	Source string
}

// disksWithoutWWN lists data disks that do not fill wwn. Optical and other
// non-disk devices are skipped. A definition that cannot be parsed, and a
// guest with no data disk, are not marked. The result never changes a disk.
func disksWithoutWWN(domainXML string) []missingDiskWWN {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				WWN    string `xml:"wwn"`
				Serial string `xml:"serial"`
				Source struct {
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
	var out []missingDiskWWN
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "disk" || strings.TrimSpace(disk.WWN) != "" {
			continue
		}
		source := strings.TrimSpace(disk.Source.File)
		if source == "" {
			source = strings.TrimSpace(disk.Source.Dev)
		}
		if source == "" {
			source = strings.TrimSpace(disk.Source.Name)
		}
		out = append(out, missingDiskWWN{Target: strings.TrimSpace(disk.Target.Dev), Source: source})
	}
	return out
}
