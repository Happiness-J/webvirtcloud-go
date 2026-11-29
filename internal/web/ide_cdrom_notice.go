package web

import (
	"encoding/xml"
	"strings"
)

// ideOpticalDrive is an optical drive whose target bus is still IDE.
// The list only names the target. It never changes the bus and never ejects
// media. Data disks and optical drives on another bus are not listed.
type ideOpticalDrive struct {
	Target string
	Bus    string
}

// ideOpticalDrives lists cdrom devices whose bus is ide. A missing bus is not
// treated as IDE. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an IDE optical drive. The result never
// changes the bus and never ejects media.
func ideOpticalDrives(domainXML string) []ideOpticalDrive {
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Target struct {
					Dev string `xml:"dev,attr"`
					Bus string `xml:"bus,attr"`
				} `xml:"target"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []ideOpticalDrive
	for _, disk := range domain.Devices.Disks {
		if !strings.EqualFold(strings.TrimSpace(disk.Device), "cdrom") {
			continue
		}
		bus := strings.ToLower(strings.TrimSpace(disk.Target.Bus))
		if strings.TrimSpace(disk.Target.Dev) == "" || bus != "ide" {
			continue
		}
		out = append(out, ideOpticalDrive{Target: disk.Target.Dev, Bus: bus})
	}
	return out
}
