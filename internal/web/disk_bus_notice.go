package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskBus is a data disk whose target does not name a known bus.
// The disk then uses the default bus. Serial and product notices are
// separate and do not fill this one. The notice only names the disk and
// never changes it.
type missingDiskBus struct {
	Target string
	Source string
}

// disksWithoutBus lists data disks that do not fill a known target bus.
// Optical and other non-disk devices are skipped. A definition that cannot
// be parsed, and a guest with no data disk, are not marked. The result
// never changes a disk.
func disksWithoutBus(domainXML string) []missingDiskBus {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Serial string `xml:"serial"`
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
	known := map[string]bool{
		"ide": true, "fdc": true, "scsi": true, "virtio": true, "xen": true,
		"usb": true, "sata": true, "sd": true, "nvme": true,
	}
	var out []missingDiskBus
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "disk" || known[strings.ToLower(strings.TrimSpace(disk.Target.Bus))] {
			continue
		}
		source := strings.TrimSpace(disk.Source.File)
		if source == "" {
			source = strings.TrimSpace(disk.Source.Dev)
		}
		if source == "" {
			source = strings.TrimSpace(disk.Source.Name)
		}
		out = append(out, missingDiskBus{Target: strings.TrimSpace(disk.Target.Dev), Source: source})
	}
	return out
}
