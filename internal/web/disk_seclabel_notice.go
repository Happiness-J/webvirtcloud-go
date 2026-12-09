package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskSecLabel is a data disk that does not name a security label.
// The disk then has no access label. The source notice is separate and does
// not fill this one. Optical disks are not included. The notice only names
// the disk and never changes it.
type missingDiskSecLabel struct {
	Target string
	Source string
}

// disksWithoutSecLabel lists data disks that do not fill seclabel model,
// label, or relabel. An empty seclabel element is not a label. Optical
// disks are not included. A known source does not count as the security
// label. A definition that cannot be parsed, and a guest with no data disk,
// are not marked. The result never changes a disk.
func disksWithoutSecLabel(domainXML string) []missingDiskSecLabel {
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
				} `xml:"target"`
				SecLabel struct {
					Model   string `xml:"model,attr"`
					Relabel string `xml:"relabel,attr"`
					Label   string `xml:"label"`
				} `xml:"seclabel"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingDiskSecLabel
	for _, disk := range domain.Devices.Disks {
		kind := strings.ToLower(strings.TrimSpace(disk.Device))
		if kind == "cdrom" || (kind != "" && kind != "disk" && kind != "lun") {
			continue
		}
		if strings.TrimSpace(disk.SecLabel.Model) != "" || strings.TrimSpace(disk.SecLabel.Label) != "" || strings.TrimSpace(disk.SecLabel.Relabel) != "" {
			continue
		}
		source := strings.TrimSpace(disk.Source.File)
		if source == "" {
			source = strings.TrimSpace(disk.Source.Dev)
		}
		if source == "" {
			source = strings.TrimSpace(disk.Source.Name)
		}
		out = append(out, missingDiskSecLabel{Target: strings.TrimSpace(disk.Target.Dev), Source: source})
	}
	return out
}
