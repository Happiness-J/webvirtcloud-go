package web

import (
	"encoding/xml"
	"strings"
)

// readonlyDisk is a data disk marked readonly. Guest writes to that disk
// are rejected. Optical drives are not listed. The notice only names the
// disk and never changes it.
type readonlyDisk struct {
	Target string
	Source string
}

// readonlyDisks lists data disks that carry a readonly element. A missing
// element is not treated as read-only. A definition that cannot be parsed is
// not marked, so a lookup failure is not shown as a read-only disk. The
// result never changes a disk.
func readonlyDisks(xmlText string) []readonlyDisk {
	if strings.TrimSpace(xmlText) == "" {
		return nil
	}
	var parsed struct {
		Devices struct {
			Disks []struct {
				Device   string    `xml:"device,attr"`
				Readonly *struct{} `xml:"readonly"`
				Source   struct {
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
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return nil
	}
	var out []readonlyDisk
	for _, disk := range parsed.Devices.Disks {
		if disk.Device != "" && disk.Device != "disk" {
			continue
		}
		if disk.Readonly == nil || disk.Target.Dev == "" {
			continue
		}
		source := disk.Source.File
		if source == "" {
			source = disk.Source.Dev
		}
		if source == "" {
			source = disk.Source.Name
		}
		out = append(out, readonlyDisk{Target: disk.Target.Dev, Source: source})
	}
	return out
}
