package web

import (
	"encoding/xml"
	"strings"
)

// defaultCacheDisk is a data disk whose driver cache mode was left empty.
// The list only names the target and never changes the cache mode. Optical
// drives and disks with an explicit cache mode are not listed.
type defaultCacheDisk struct {
	Target string
	Source string
}

func defaultCacheDisks(domainXML string) []defaultCacheDisk {
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Driver struct {
					Cache string `xml:"cache,attr"`
				} `xml:"driver"`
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
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []defaultCacheDisk
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "" && disk.Device != "disk" {
			continue
		}
		if strings.TrimSpace(disk.Driver.Cache) != "" || strings.TrimSpace(disk.Target.Dev) == "" {
			continue
		}
		source := disk.Source.File
		if source == "" {
			source = disk.Source.Dev
		}
		out = append(out, defaultCacheDisk{Target: disk.Target.Dev, Source: source})
	}
	return out
}
