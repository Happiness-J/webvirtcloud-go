package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskFormat is a data disk whose driver does not name a known
// storage format. The disk then uses the default format. The driver name is
// a separate notice and does not fill this one. The notice only names the
// disk and never changes it.
type missingDiskFormat struct {
	Target string
	Source string
}

// disksWithoutFormat lists data disks that do not fill a known driver type.
// Optical and other non-disk devices are skipped. A definition that cannot
// be parsed, and a guest with no data disk, are not marked. The result never
// changes a disk.
func disksWithoutFormat(domainXML string) []missingDiskFormat {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Driver struct {
					Name   string `xml:"name,attr"`
					Format string `xml:"type,attr"`
				} `xml:"driver"`
				Source struct {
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
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	known := map[string]bool{
		"raw": true, "dir": true, "bochs": true, "cloop": true, "dmg": true,
		"iso": true, "vpc": true, "vdi": true, "fat": true, "vhd": true,
		"ploop": true, "luks": true, "cow": true, "qcow": true, "qcow2": true,
		"qed": true, "vmdk": true, "aio": true,
	}
	var out []missingDiskFormat
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "" && !strings.EqualFold(strings.TrimSpace(disk.Device), "disk") {
			continue
		}
		if known[strings.ToLower(strings.TrimSpace(disk.Driver.Format))] {
			continue
		}
		source := strings.TrimSpace(disk.Source.File)
		if source == "" {
			source = strings.TrimSpace(disk.Source.Dev)
		}
		if source == "" {
			source = strings.TrimSpace(disk.Source.Name)
		}
		out = append(out, missingDiskFormat{Target: strings.TrimSpace(disk.Target.Dev), Source: source})
	}
	return out
}
