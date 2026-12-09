package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// missingDiskIOThread is a disk whose driver names an IO thread that is
// blank or not a positive integer. The disk then has no usable IO thread.
// A driver that omits iothread is not marked. The driver name is not
// consulted here. The notice only names the disk and never changes it.
type missingDiskIOThread struct {
	Target string
	Source string
}

// disksWithoutIOThread lists disks that have a driver iothread attribute
// present but empty or not a positive whole number. A driver that omits
// iothread is not marked. Optical disks are included because the attribute
// is on the driver, not on the device kind. A definition that cannot be
// parsed, and a guest with no such disk, are not marked. The result never
// changes a disk.
func disksWithoutIOThread(domainXML string) []missingDiskIOThread {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Disks []struct {
				Driver struct {
					IOThread *string `xml:"iothread,attr"`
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
	var out []missingDiskIOThread
	for _, disk := range domain.Devices.Disks {
		if disk.Driver.IOThread == nil {
			continue
		}
		value, err := strconv.ParseUint(strings.TrimSpace(*disk.Driver.IOThread), 10, 64)
		if err == nil && value > 0 {
			continue
		}
		source := strings.TrimSpace(disk.Source.File)
		if source == "" {
			source = strings.TrimSpace(disk.Source.Dev)
		}
		if source == "" {
			source = strings.TrimSpace(disk.Source.Name)
		}
		out = append(out, missingDiskIOThread{
			Target: strings.TrimSpace(disk.Target.Dev),
			Source: source,
		})
	}
	return out
}
