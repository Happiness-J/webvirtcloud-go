package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskProtocol is a network data disk whose source does not name a
// known protocol. The disk then has no network protocol. The disk bus is a
// separate notice and does not fill this one. The notice only names the
// disk and never changes it.
type missingDiskProtocol struct {
	Target string
	Source string
}

// disksWithoutProtocol lists network data disks that do not fill a known
// source protocol. File, block, and optical devices are skipped. A
// definition that cannot be parsed, and a guest with no network disk, are
// not marked. The result never changes a disk.
func disksWithoutProtocol(domainXML string) []missingDiskProtocol {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Disks []struct {
				Type   string `xml:"type,attr"`
				Device string `xml:"device,attr"`
				Source struct {
					Protocol string `xml:"protocol,attr"`
					Name     string `xml:"name,attr"`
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
		"nbd": true, "rbd": true, "iscsi": true, "http": true, "https": true,
		"ftp": true, "ftps": true, "ssh": true, "gluster": true, "nfs": true,
		"sheepdog": true, "tftp": true,
	}
	var out []missingDiskProtocol
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "disk" || !strings.EqualFold(strings.TrimSpace(disk.Type), "network") {
			continue
		}
		if known[strings.ToLower(strings.TrimSpace(disk.Source.Protocol))] {
			continue
		}
		out = append(out, missingDiskProtocol{
			Target: strings.TrimSpace(disk.Target.Dev),
			Source: strings.TrimSpace(disk.Source.Name),
		})
	}
	return out
}
