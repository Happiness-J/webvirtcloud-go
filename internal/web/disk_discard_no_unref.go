package web

import (
	"encoding/xml"
	"strings"
)

// discardNoUnrefDisk is a disk whose driver does not set discard_no_unref
// to on. Discard can still rewrite blocks that have no reference. Discard
// granularity and zero detection are different settings and do not fill this
// one. The notice only names the disk and never changes it.
type discardNoUnrefDisk struct {
	Target string
	Source string
}

// disksWithoutDiscardNoUnref lists disks that already exist but do not set
// driver discard_no_unref to on. A missing, blank, or other value is marked.
// A definition that cannot be parsed, and a guest with no disk, are not
// marked. Optical and other non-disk devices are skipped. Any bus is listed,
// because the backlog asks for every existing disk rather than virtio only.
// The result never changes a disk.
func disksWithoutDiscardNoUnref(domainXML string) []discardNoUnrefDisk {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Driver struct {
					DiscardNoUnref string `xml:"discard_no_unref,attr"`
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
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []discardNoUnrefDisk
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "" && !strings.EqualFold(strings.TrimSpace(disk.Device), "disk") {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(disk.Driver.DiscardNoUnref), "on") {
			continue
		}
		source := disk.Source.File
		if source == "" {
			source = disk.Source.Dev
		}
		out = append(out, discardNoUnrefDisk{
			Target: strings.TrimSpace(disk.Target.Dev),
			Source: strings.TrimSpace(source),
		})
	}
	return out
}
