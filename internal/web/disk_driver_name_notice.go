package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskDriverName is a data disk whose driver does not name itself.
// The disk then uses the default driver. The I/O mode is a separate notice
// and does not fill this one. The notice only names the disk and never
// changes it.
type missingDiskDriverName struct {
	Target string
	Source string
}

// disksWithoutDriverName lists data disks that do not fill driver name.
// Optical and other non-disk devices are skipped. A definition that cannot
// be parsed, and a guest with no data disk, are not marked. The result
// never changes a disk.
func disksWithoutDriverName(domainXML string) []missingDiskDriverName {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Driver struct {
					Name string `xml:"name,attr"`
					IO   string `xml:"io,attr"`
				} `xml:"driver"`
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
	var out []missingDiskDriverName
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "disk" || strings.TrimSpace(disk.Driver.Name) != "" {
			continue
		}
		source := strings.TrimSpace(disk.Source.File)
		if source == "" {
			source = strings.TrimSpace(disk.Source.Dev)
		}
		if source == "" {
			source = strings.TrimSpace(disk.Source.Name)
		}
		out = append(out, missingDiskDriverName{Target: strings.TrimSpace(disk.Target.Dev), Source: source})
	}
	return out
}
