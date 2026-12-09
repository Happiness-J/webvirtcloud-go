package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskTray is a disk whose tray state is not open or closed. The
// guest then has no recorded tray position for ejectable media. The
// removable notice is separate and does not fill this one. Optical disks are
// included. The notice only names the disk and never changes it.
type missingDiskTray struct {
	Target string
	Source string
}

// disksWithoutTray lists disks whose target tray attribute is not open or
// closed. Optical disks are included. A known removable setting does not
// count as the tray state. A definition that cannot be parsed, and a guest
// with no disk, are not marked. The result never changes a disk.
func disksWithoutTray(domainXML string) []missingDiskTray {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Disks []struct {
				Source struct {
					File string `xml:"file,attr"`
					Dev  string `xml:"dev,attr"`
					Name string `xml:"name,attr"`
				} `xml:"source"`
				Target struct {
					Dev  string `xml:"dev,attr"`
					Tray string `xml:"tray,attr"`
				} `xml:"target"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingDiskTray
	for _, disk := range domain.Devices.Disks {
		switch strings.ToLower(strings.TrimSpace(disk.Target.Tray)) {
		case "open", "closed":
			continue
		}
		source := strings.TrimSpace(disk.Source.File)
		if source == "" {
			source = strings.TrimSpace(disk.Source.Dev)
		}
		if source == "" {
			source = strings.TrimSpace(disk.Source.Name)
		}
		out = append(out, missingDiskTray{Target: strings.TrimSpace(disk.Target.Dev), Source: source})
	}
	return out
}
