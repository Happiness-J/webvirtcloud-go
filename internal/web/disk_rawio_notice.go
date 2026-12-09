package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskRawIO is a block-backed data disk whose raw I/O setting is not
// yes or no. The disk then does not say whether it bypasses the cache. The
// driver name is a separate notice and does not fill this one. File-backed
// disks and optical disks are not included. The notice only names the disk
// and never changes it.
type missingDiskRawIO struct {
	Target string
	Source string
}

// disksWithoutRawIO lists block-backed data disks whose source rawio
// attribute is not yes or no. File-backed disks and optical disks are not
// included. A known driver name does not count as the raw I/O setting. A
// definition that cannot be parsed, and a guest with no block data disk,
// are not marked. The result never changes a disk.
func disksWithoutRawIO(domainXML string) []missingDiskRawIO {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Driver struct {
					Name string `xml:"name,attr"`
				} `xml:"driver"`
				Source struct {
					Dev   string `xml:"dev,attr"`
					File  string `xml:"file,attr"`
					Name  string `xml:"name,attr"`
					RawIO string `xml:"rawio,attr"`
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
	var out []missingDiskRawIO
	for _, disk := range domain.Devices.Disks {
		kind := strings.ToLower(strings.TrimSpace(disk.Device))
		if kind != "disk" && kind != "lun" {
			continue
		}
		if strings.TrimSpace(disk.Source.Dev) == "" {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(disk.Source.RawIO)) {
		case "yes", "no":
			continue
		}
		out = append(out, missingDiskRawIO{Target: strings.TrimSpace(disk.Target.Dev), Source: strings.TrimSpace(disk.Source.Dev)})
	}
	return out
}
