package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskReadError is a data disk whose driver does not name a read
// error policy. A read failure then follows the default policy. The write
// error policy is a separate notice and does not fill this one. The notice
// only names the disk and never changes it.
type missingDiskReadError struct {
	Target string
	Source string
}

// disksWithoutReadError lists data disks that do not fill rerror_policy.
// Optical and other non-disk devices are skipped. A definition that cannot
// be parsed, and a guest with no data disk, are not marked. The result never
// changes a disk.
func disksWithoutReadError(domainXML string) []missingDiskReadError {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Driver struct {
					ReadError  string `xml:"rerror_policy,attr"`
					WriteError string `xml:"error_policy,attr"`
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
	known := map[string]bool{"stop": true, "report": true, "ignore": true}
	var out []missingDiskReadError
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "" && !strings.EqualFold(strings.TrimSpace(disk.Device), "disk") {
			continue
		}
		if known[strings.ToLower(strings.TrimSpace(disk.Driver.ReadError))] {
			continue
		}
		source := strings.TrimSpace(disk.Source.File)
		if source == "" {
			source = strings.TrimSpace(disk.Source.Dev)
		}
		if source == "" {
			source = strings.TrimSpace(disk.Source.Name)
		}
		out = append(out, missingDiskReadError{Target: strings.TrimSpace(disk.Target.Dev), Source: source})
	}
	return out
}
