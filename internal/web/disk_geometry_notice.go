package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// missingDiskGeometry is a data disk whose geometry does not give positive
// cylinder, head, and sector counts. The guest then keeps the default
// cylinder geometry. The target, bus, and device kind are separate notices
// and do not fill this one. The notice only names the disk and never
// changes it.
type missingDiskGeometry struct {
	Target string
	Source string
}

// disksWithoutGeometry lists data disks whose geometry cyls, heads, or secs
// is missing or not a positive integer. Optical disks are not included. A
// known target, bus, or device kind does not count as geometry. A definition
// that cannot be parsed, and a guest with no data disk, are not marked. The
// result never changes a disk.
func disksWithoutGeometry(domainXML string) []missingDiskGeometry {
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
				} `xml:"target"`
				Geometry struct {
					Cyls  string `xml:"cyls,attr"`
					Heads string `xml:"heads,attr"`
					Secs  string `xml:"secs,attr"`
				} `xml:"geometry"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingDiskGeometry
	for _, disk := range domain.Devices.Disks {
		if strings.EqualFold(strings.TrimSpace(disk.Device), "cdrom") {
			continue
		}
		geometry := disk.Geometry
		if positiveGeometry(geometry.Cyls) && positiveGeometry(geometry.Heads) && positiveGeometry(geometry.Secs) {
			continue
		}
		source := strings.TrimSpace(disk.Source.File)
		if source == "" {
			source = strings.TrimSpace(disk.Source.Dev)
		}
		if source == "" {
			source = strings.TrimSpace(disk.Source.Name)
		}
		out = append(out, missingDiskGeometry{Target: strings.TrimSpace(disk.Target.Dev), Source: source})
	}
	return out
}

func positiveGeometry(value string) bool {
	number, err := strconv.ParseUint(strings.TrimSpace(value), 10, 32)
	return err == nil && number > 0
}
