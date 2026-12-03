package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskVendor is a data disk that does not name a vendor. The guest
// then sees the default vendor. A serial number is a separate notice and
// does not fill this one. The notice only names the disk and never changes it.
type missingDiskVendor struct {
	Target string
	Source string
}

// disksWithoutVendor lists data disks that do not fill vendor. Optical and
// other non-disk devices are skipped. A definition that cannot be parsed,
// and a guest with no data disk, are not marked. The result never changes
// a disk.
func disksWithoutVendor(domainXML string) []missingDiskVendor {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Vendor string `xml:"vendor"`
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
	var out []missingDiskVendor
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "disk" || strings.TrimSpace(disk.Vendor) != "" {
			continue
		}
		source := strings.TrimSpace(disk.Source.File)
		if source == "" {
			source = strings.TrimSpace(disk.Source.Dev)
		}
		if source == "" {
			source = strings.TrimSpace(disk.Source.Name)
		}
		out = append(out, missingDiskVendor{Target: strings.TrimSpace(disk.Target.Dev), Source: source})
	}
	return out
}
