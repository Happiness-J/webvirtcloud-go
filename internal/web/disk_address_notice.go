package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskAddress is a data disk that does not name an address type. The
// disk then has no recognizable address. The target and bus notices are
// separate and do not fill this one. Optical disks are not included. The
// notice only names the disk and never changes it.
type missingDiskAddress struct {
	Target string
	Source string
}

// disksWithoutAddress lists data disks that do not fill address type.
// Optical disks are not included. A known target or bus does not count as
// the address. A definition that cannot be parsed, and a guest with no data
// disk, are not marked. The result never changes a disk.
func disksWithoutAddress(domainXML string) []missingDiskAddress {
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
					Bus string `xml:"bus,attr"`
				} `xml:"target"`
				Address struct {
					Type string `xml:"type,attr"`
				} `xml:"address"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingDiskAddress
	for _, disk := range domain.Devices.Disks {
		kind := strings.ToLower(strings.TrimSpace(disk.Device))
		if kind == "cdrom" || (kind != "" && kind != "disk" && kind != "lun") {
			continue
		}
		if strings.TrimSpace(disk.Address.Type) != "" {
			continue
		}
		source := strings.TrimSpace(disk.Source.File)
		if source == "" {
			source = strings.TrimSpace(disk.Source.Dev)
		}
		if source == "" {
			source = strings.TrimSpace(disk.Source.Name)
		}
		out = append(out, missingDiskAddress{Target: strings.TrimSpace(disk.Target.Dev), Source: source})
	}
	return out
}
