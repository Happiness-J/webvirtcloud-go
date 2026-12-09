package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// missingDiskBootOrder is a data disk that has a boot element but does not
// give it a numeric order. An omitted boot element keeps the firmware default
// and is not marked. The existing blank-order notice is separate. The notice
// only names the disk and never changes it.
type missingDiskBootOrder struct {
	Target string
	Source string
}

// disksWithInvalidBootOrder lists data disks whose boot element is present
// but whose order is empty or not a whole number. A disk that omits boot is
// not marked. Optical disks are skipped. A known target or bus does not count
// as the order. A definition that cannot be parsed, and a guest with no such
// disk, are not marked. The result never changes a disk.
func disksWithInvalidBootOrder(domainXML string) []missingDiskBootOrder {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Boot   *struct {
					Order string `xml:"order,attr"`
				} `xml:"boot"`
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
	var out []missingDiskBootOrder
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "disk" || disk.Boot == nil {
			continue
		}
		value := strings.TrimSpace(disk.Boot.Order)
		if value != "" {
			if _, err := strconv.ParseUint(value, 10, 32); err == nil {
				continue
			}
		}
		source := strings.TrimSpace(disk.Source.File)
		if source == "" {
			source = strings.TrimSpace(disk.Source.Dev)
		}
		if source == "" {
			source = strings.TrimSpace(disk.Source.Name)
		}
		out = append(out, missingDiskBootOrder{
			Target: strings.TrimSpace(disk.Target.Dev),
			Source: source,
		})
	}
	return out
}
