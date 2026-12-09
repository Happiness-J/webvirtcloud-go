package web

import (
	"encoding/xml"
	"strings"
)

// diskBackingChain is a data disk that names a backing image. The lower
// image of an incremental disk is then visible. The source and format
// notices are separate and do not fill this one. The notice only names the
// disk and never changes it.
type diskBackingChain struct {
	Target  string
	Source  string
	Backing string
}

// disksWithBackingStore lists data disks that fill a backingStore. An empty
// backingStore element is not a chain. Optical disks are not included. A
// known source or format does not count as a backing image. A definition
// that cannot be parsed, and a guest with no data disk, are not marked. The
// result never changes a disk.
func disksWithBackingStore(domainXML string) []diskBackingChain {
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
				Backing struct {
					Source struct {
						File string `xml:"file,attr"`
						Dev  string `xml:"dev,attr"`
						Name string `xml:"name,attr"`
					} `xml:"source"`
					Format struct {
						Type string `xml:"type,attr"`
					} `xml:"format"`
				} `xml:"backingStore"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []diskBackingChain
	for _, disk := range domain.Devices.Disks {
		if strings.EqualFold(strings.TrimSpace(disk.Device), "cdrom") {
			continue
		}
		backing := strings.TrimSpace(disk.Backing.Source.File)
		if backing == "" {
			backing = strings.TrimSpace(disk.Backing.Source.Dev)
		}
		if backing == "" {
			backing = strings.TrimSpace(disk.Backing.Source.Name)
		}
		if backing == "" {
			backing = strings.TrimSpace(disk.Backing.Format.Type)
		}
		if backing == "" {
			continue
		}
		source := strings.TrimSpace(disk.Source.File)
		if source == "" {
			source = strings.TrimSpace(disk.Source.Dev)
		}
		if source == "" {
			source = strings.TrimSpace(disk.Source.Name)
		}
		out = append(out, diskBackingChain{
			Target:  strings.TrimSpace(disk.Target.Dev),
			Source:  source,
			Backing: backing,
		})
	}
	return out
}
