package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskKind is a disk whose device kind is not disk, cdrom, floppy, or
// lun. The disk then uses the default kind. The bus and format notices are
// separate and do not fill this one. The notice only names the disk and
// never changes it.
type missingDiskKind struct {
	Target string
	Source string
}

// disksWithoutDeviceKind lists disks that do not fill a known device kind.
// Optical disks are included, because a missing kind is not the same as a
// known optical device. A definition that cannot be parsed, and a guest
// with no disk, are not marked. The result never changes a disk.
func disksWithoutDeviceKind(domainXML string) []missingDiskKind {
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
					Dev string `xml:"dev,attr"`
					Bus string `xml:"bus,attr"`
				} `xml:"target"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	known := map[string]bool{"disk": true, "cdrom": true, "floppy": true, "lun": true}
	var out []missingDiskKind
	for _, disk := range domain.Devices.Disks {
		if known[strings.ToLower(strings.TrimSpace(disk.Device))] {
			continue
		}
		source := strings.TrimSpace(disk.Source.File)
		if source == "" {
			source = strings.TrimSpace(disk.Source.Dev)
		}
		if source == "" {
			source = strings.TrimSpace(disk.Source.Name)
		}
		out = append(out, missingDiskKind{Target: strings.TrimSpace(disk.Target.Dev), Source: source})
	}
	return out
}
