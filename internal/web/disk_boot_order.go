package web

import (
	"encoding/xml"
	"strings"
)

// blankBootOrderDisk is a disk whose boot order was left empty. Libvirt
// treats a missing boot element, and a missing or blank order, as the
// firmware default order. Startup policy decides what happens when the file
// is missing and does not fill this order. The notice never changes the disk.
type blankBootOrderDisk struct {
	Target string
	Source string
}

// disksWithoutBootOrder lists disks that already exist but do not fill boot
// order. A definition that cannot be parsed, and a guest with no disk, are
// not marked. Any bus is listed, because the backlog asks for every existing
// disk rather than virtio only. Optical drives are disks of device cdrom and
// are not listed. The result never changes a disk.
func disksWithoutBootOrder(domainXML string) []blankBootOrderDisk {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Boot   struct {
					Order string `xml:"order,attr"`
				} `xml:"boot"`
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
	var out []blankBootOrderDisk
	for _, disk := range domain.Devices.Disks {
		device := strings.ToLower(strings.TrimSpace(disk.Device))
		if device != "" && device != "disk" {
			continue
		}
		target := strings.TrimSpace(disk.Target.Dev)
		if target == "" {
			continue
		}
		if strings.TrimSpace(disk.Boot.Order) != "" {
			continue
		}
		source := disk.Source.File
		if source == "" {
			source = disk.Source.Dev
		}
		out = append(out, blankBootOrderDisk{Target: target, Source: source})
	}
	return out
}
