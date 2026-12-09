package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskSGIO is a SCSI data disk whose SCSI generic I/O policy is not
// filtered, unfiltered, or virtio-scsilun. The passthrough disk then has no
// generic I/O policy. The SCSI controller model is a separate notice and
// does not fill this one. Disks on another bus and optical disks are not
// included. The notice only names the disk and never changes it.
type missingDiskSGIO struct {
	Target string
	Source string
}

// disksWithoutSGIO lists SCSI data disks whose source sgio attribute is not
// filtered, unfiltered, or virtio-scsilun. Disks on another bus and optical
// disks are not included. A known SCSI controller model does not count as
// the generic I/O policy. A definition that cannot be parsed, and a guest
// with no SCSI data disk, are not marked. The result never changes a disk.
func disksWithoutSGIO(domainXML string) []missingDiskSGIO {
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
					SGIO string `xml:"sgio,attr"`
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
	var out []missingDiskSGIO
	for _, disk := range domain.Devices.Disks {
		kind := strings.ToLower(strings.TrimSpace(disk.Device))
		if kind != "disk" && kind != "lun" {
			continue
		}
		if strings.ToLower(strings.TrimSpace(disk.Target.Bus)) != "scsi" {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(disk.Source.SGIO)) {
		case "filtered", "unfiltered", "virtio-scsilun":
			continue
		}
		source := strings.TrimSpace(disk.Source.File)
		if source == "" {
			source = strings.TrimSpace(disk.Source.Dev)
		}
		if source == "" {
			source = strings.TrimSpace(disk.Source.Name)
		}
		out = append(out, missingDiskSGIO{Target: strings.TrimSpace(disk.Target.Dev), Source: source})
	}
	return out
}
