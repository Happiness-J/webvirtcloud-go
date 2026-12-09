package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskSnapshotPolicy is a data disk whose snapshot policy is not a
// known value. Snapshots then follow the default policy. The source and
// format notices are separate and do not fill this one. The notice only
// names the disk and never changes it.
type missingDiskSnapshotPolicy struct {
	Target string
	Source string
}

// disksWithoutSnapshotPolicy lists data disks whose snapshot attribute is
// not internal, external, or no. Optical disks are not included. A known
// source or format does not count as a snapshot policy. A definition that
// cannot be parsed, and a guest with no data disk, are not marked. The
// result never changes a disk.
func disksWithoutSnapshotPolicy(domainXML string) []missingDiskSnapshotPolicy {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Disks []struct {
				Device   string `xml:"device,attr"`
				Snapshot string `xml:"snapshot,attr"`
				Source   struct {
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
	var out []missingDiskSnapshotPolicy
	for _, disk := range domain.Devices.Disks {
		if strings.EqualFold(strings.TrimSpace(disk.Device), "cdrom") {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(disk.Snapshot)) {
		case "internal", "external", "no":
			continue
		}
		source := strings.TrimSpace(disk.Source.File)
		if source == "" {
			source = strings.TrimSpace(disk.Source.Dev)
		}
		if source == "" {
			source = strings.TrimSpace(disk.Source.Name)
		}
		out = append(out, missingDiskSnapshotPolicy{Target: strings.TrimSpace(disk.Target.Dev), Source: source})
	}
	return out
}
