package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskSerial is a data disk that does not name a serial. The disk
// then has no stable identifier. Logical sector size and physical block
// size are separate notices and do not fill this one. The notice only names
// the disk and never changes it.
type missingDiskSerial struct {
	Target string
	Source string
}

// disksWithoutSerial lists data disks that do not fill serial. Optical and
// other non-disk devices are skipped. A definition that cannot be parsed,
// and a guest with no data disk, are not marked. The result never changes
// a disk.
func disksWithoutSerial(domainXML string) []missingDiskSerial {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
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
	var out []missingDiskSerial
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "disk" || strings.TrimSpace(disk.Serial) != "" {
			continue
		}
		source := strings.TrimSpace(disk.Source.File)
		if source == "" {
			source = strings.TrimSpace(disk.Source.Dev)
		}
		if source == "" {
			source = strings.TrimSpace(disk.Source.Name)
		}
		out = append(out, missingDiskSerial{Target: strings.TrimSpace(disk.Target.Dev), Source: source})
	}
	return out
}
