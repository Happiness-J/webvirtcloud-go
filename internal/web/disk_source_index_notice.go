package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// missingDiskSourceIndex is a data disk whose source index is present but
// not a whole number. A disk with several sources then has no usable source
// number. An omitted index is not marked. The source and target notices are
// separate and do not fill this one. The notice only names the disk and
// never changes it.
type missingDiskSourceIndex struct {
	Target string
	Source string
}

// disksWithoutSourceIndex lists data disks whose source index attribute is
// present but empty or not a non-negative integer. An omitted index is not
// marked. Optical disks are not included. A known source or target does not
// count as an index. A definition that cannot be parsed, and a guest with no
// data disk, are not marked. The result never changes a disk.
func disksWithoutSourceIndex(domainXML string) []missingDiskSourceIndex {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Source struct {
					File  string  `xml:"file,attr"`
					Dev   string  `xml:"dev,attr"`
					Name  string  `xml:"name,attr"`
					Index *string `xml:"index,attr"`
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
	var out []missingDiskSourceIndex
	for _, disk := range domain.Devices.Disks {
		if strings.EqualFold(strings.TrimSpace(disk.Device), "cdrom") {
			continue
		}
		if disk.Source.Index == nil {
			continue
		}
		value := strings.TrimSpace(*disk.Source.Index)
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
		out = append(out, missingDiskSourceIndex{Target: strings.TrimSpace(disk.Target.Dev), Source: source})
	}
	return out
}
