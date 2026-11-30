package web

import (
	"encoding/xml"
	"strings"
)

// shareableDisk is a data disk marked shareable. The same image can then be
// written by more than one virtual machine at once. Optical drives are not
// listed. The notice only names the disk and never changes it.
type shareableDisk struct {
	Target string
	Source string
}

// shareableDisks lists data disks that carry a shareable element. A missing
// element is not treated as shared. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as a shared disk. The result never
// changes a disk.
func shareableDisks(xmlText string) []shareableDisk {
	if strings.TrimSpace(xmlText) == "" {
		return nil
	}
	var parsed struct {
		Devices struct {
			Disks []struct {
				Device    string    `xml:"device,attr"`
				Shareable *struct{} `xml:"shareable"`
				Source    struct {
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
	var out []shareableDisk
	for _, disk := range parsed.Devices.Disks {
		if disk.Device != "" && disk.Device != "disk" {
			continue
		}
		if disk.Shareable == nil || disk.Target.Dev == "" {
			continue
		}
		source := disk.Source.File
		if source == "" {
			source = disk.Source.Dev
		}
		if source == "" {
			source = disk.Source.Name
		}
		out = append(out, shareableDisk{Target: disk.Target.Dev, Source: source})
	}
	return out
}
