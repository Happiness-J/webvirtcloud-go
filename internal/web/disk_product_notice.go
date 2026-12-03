package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskProduct is a data disk that does not name a product. The guest
// then sees the default product name. Vendor and serial notices are separate
// and do not fill this one. The notice only names the disk and never changes it.
type missingDiskProduct struct {
	Target string
	Source string
}

// disksWithoutProduct lists data disks that do not fill product. Optical and
// other non-disk devices are skipped. A definition that cannot be parsed,
// and a guest with no data disk, are not marked. The result never changes
// a disk.
func disksWithoutProduct(domainXML string) []missingDiskProduct {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Disks []struct {
				Device  string `xml:"device,attr"`
				Product string `xml:"product"`
				Vendor  string `xml:"vendor"`
				Serial  string `xml:"serial"`
				Source  struct {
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
	var out []missingDiskProduct
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "disk" || strings.TrimSpace(disk.Product) != "" {
			continue
		}
		source := strings.TrimSpace(disk.Source.File)
		if source == "" {
			source = strings.TrimSpace(disk.Source.Dev)
		}
		if source == "" {
			source = strings.TrimSpace(disk.Source.Name)
		}
		out = append(out, missingDiskProduct{Target: strings.TrimSpace(disk.Target.Dev), Source: source})
	}
	return out
}
