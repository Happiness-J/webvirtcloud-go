package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskTarget is a disk whose target does not name a guest device.
// The disk then has no guest device name. The bus and device kind are
// separate notices and do not fill this one. The notice only names the
// disk and never changes it.
type missingDiskTarget struct {
	Source string
	Kind   string
}

// disksWithoutTarget lists disks that do not fill target dev. Optical disks
// are included, because a missing guest device name is not the same as a
// known optical device. A definition that cannot be parsed, and a guest
// with no disk, are not marked. The result never changes a disk.
func disksWithoutTarget(domainXML string) []missingDiskTarget {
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
	var out []missingDiskTarget
	for _, disk := range domain.Devices.Disks {
		if strings.TrimSpace(disk.Target.Dev) != "" {
			continue
		}
		source := strings.TrimSpace(disk.Source.File)
		if source == "" {
			source = strings.TrimSpace(disk.Source.Dev)
		}
		if source == "" {
			source = strings.TrimSpace(disk.Source.Name)
		}
		out = append(out, missingDiskTarget{Source: source, Kind: strings.TrimSpace(disk.Device)})
	}
	return out
}
