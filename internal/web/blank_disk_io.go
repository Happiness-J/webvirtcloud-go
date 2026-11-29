package web

import (
	"encoding/xml"
	"strings"
)

// blankIODisk is a data disk whose driver IO mode was left empty.
// The list only names the target and never changes the IO mode. Optical
// drives and disks with an explicit io attribute are not listed.
type blankIODisk struct {
	Target string
	Source string
}

// blankIODisks lists data disks whose driver io attribute is empty or missing.
// A definition that cannot be parsed is not marked, so a lookup failure is not
// shown as a blank IO mode. The result never changes the IO mode.
func blankIODisks(domainXML string) []blankIODisk {
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Driver struct {
					IO string `xml:"io,attr"`
				} `xml:"driver"`
				Source struct {
					File string `xml:"file,attr"`
					Dev  string `xml:"dev,attr"`
				} `xml:"source"`
				Target struct {
					Dev string `xml:"dev,attr"`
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
	var out []blankIODisk
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "" && !strings.EqualFold(strings.TrimSpace(disk.Device), "disk") {
			continue
		}
		if strings.TrimSpace(disk.Target.Dev) == "" || strings.TrimSpace(disk.Driver.IO) != "" {
			continue
		}
		source := disk.Source.File
		if source == "" {
			source = disk.Source.Dev
		}
		out = append(out, blankIODisk{Target: disk.Target.Dev, Source: source})
	}
	return out
}
