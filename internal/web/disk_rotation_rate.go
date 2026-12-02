package web

import (
	"encoding/xml"
	"strings"
)

// blankRotationRateDisk is a disk whose target leaves rotation_rate empty.
// The guest still sees the default spin rate. Queue depth and async mode
// are different settings and do not fill this one. The notice only names
// the disk and never changes it.
type blankRotationRateDisk struct {
	Target string
	Source string
}

// disksWithoutRotationRate lists disks that already exist but do not fill
// target rotation_rate. A missing or blank value is marked. A definition
// that cannot be parsed, and a guest with no disk, are not marked. Optical
// and other non-disk devices are skipped. Any bus is listed, because the
// backlog asks for every existing disk rather than virtio only. The result
// never changes a disk.
func disksWithoutRotationRate(domainXML string) []blankRotationRateDisk {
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
				} `xml:"source"`
				Target struct {
					Dev          string `xml:"dev,attr"`
					RotationRate string `xml:"rotation_rate,attr"`
				} `xml:"target"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []blankRotationRateDisk
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "" && !strings.EqualFold(strings.TrimSpace(disk.Device), "disk") {
			continue
		}
		if strings.TrimSpace(disk.Target.RotationRate) != "" {
			continue
		}
		source := disk.Source.File
		if source == "" {
			source = disk.Source.Dev
		}
		out = append(out, blankRotationRateDisk{
			Target: strings.TrimSpace(disk.Target.Dev),
			Source: strings.TrimSpace(source),
		})
	}
	return out
}
