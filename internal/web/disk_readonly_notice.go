package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskReadonly is a data disk that does not say whether it is
// read-only. The device kind notice is separate and does not fill this one.
// Optical disks are not included. The notice only names the disk and never
// changes it.
type missingDiskReadonly struct {
	Target string
	Source string
}

// disksWithoutReadonly lists data disks that do not have a readonly element.
// Optical disks are skipped. A known device kind or target does not count as
// the read-only mark. A definition that cannot be parsed, and a guest with
// no data disk, are not marked. The result never changes a disk.
func disksWithoutReadonly(domainXML string) []missingDiskReadonly {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Disks []struct {
				Device   string    `xml:"device,attr"`
				Readonly *struct{} `xml:"readonly"`
				Source   struct {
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
	var out []missingDiskReadonly
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "disk" || disk.Readonly != nil {
			continue
		}
		source := strings.TrimSpace(disk.Source.File)
		if source == "" {
			source = strings.TrimSpace(disk.Source.Dev)
		}
		if source == "" {
			source = strings.TrimSpace(disk.Source.Name)
		}
		out = append(out, missingDiskReadonly{
			Target: strings.TrimSpace(disk.Target.Dev),
			Source: source,
		})
	}
	return out
}
