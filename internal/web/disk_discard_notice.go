package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskDiscard is a data disk whose discard attribute is present but
// not a known policy. An omitted discard attribute uses the default and is
// not marked. The existing discard-off notice is separate. Optical disks are
// not included. The notice only names the disk and never changes it.
type missingDiskDiscard struct {
	Target string
	Source string
}

// disksWithInvalidDiscard lists data disks whose driver discard attribute is
// present but empty or not unmap or ignore. A disk that omits discard is not
// marked. Optical disks are skipped. A known driver name does not count as
// the discard policy. A definition that cannot be parsed, and a guest with
// no such disk, are not marked. The result never changes a disk.
func disksWithInvalidDiscard(domainXML string) []missingDiskDiscard {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Driver *struct {
					Discard *string `xml:"discard,attr"`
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
	known := map[string]bool{"unmap": true, "ignore": true}
	var out []missingDiskDiscard
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "disk" || disk.Driver == nil || disk.Driver.Discard == nil {
			continue
		}
		if known[strings.ToLower(strings.TrimSpace(*disk.Driver.Discard))] {
			continue
		}
		source := strings.TrimSpace(disk.Source.File)
		if source == "" {
			source = strings.TrimSpace(disk.Source.Dev)
		}
		if source == "" {
			source = strings.TrimSpace(disk.Source.Name)
		}
		out = append(out, missingDiskDiscard{
			Target: strings.TrimSpace(disk.Target.Dev),
			Source: source,
		})
	}
	return out
}
