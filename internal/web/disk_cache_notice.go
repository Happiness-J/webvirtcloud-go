package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskCache is a data disk whose cache attribute is present but not a
// known mode. An omitted cache attribute uses the default and is not marked.
// The existing default-cache notice is separate. Optical disks are not
// included. The notice only names the disk and never changes it.
type missingDiskCache struct {
	Target string
	Source string
}

// disksWithInvalidCache lists data disks whose driver cache attribute is
// present but empty or not none, writethrough, writeback, directsync, or
// unsafe. A disk that omits cache is not marked. Optical disks are skipped.
// A known driver name does not count as the cache mode. A definition that
// cannot be parsed, and a guest with no such disk, are not marked. The
// result never changes a disk.
func disksWithInvalidCache(domainXML string) []missingDiskCache {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Driver *struct {
					Cache *string `xml:"cache,attr"`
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
		"none": true, "writethrough": true, "writeback": true,
		"directsync": true, "unsafe": true,
	}
	var out []missingDiskCache
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "disk" || disk.Driver == nil || disk.Driver.Cache == nil {
			continue
		}
		if known[strings.ToLower(strings.TrimSpace(*disk.Driver.Cache))] {
			continue
		}
		source := strings.TrimSpace(disk.Source.File)
		if source == "" {
			source = strings.TrimSpace(disk.Source.Dev)
		}
		if source == "" {
			source = strings.TrimSpace(disk.Source.Name)
		}
		out = append(out, missingDiskCache{
			Target: strings.TrimSpace(disk.Target.Dev),
			Source: source,
		})
	}
	return out
}
