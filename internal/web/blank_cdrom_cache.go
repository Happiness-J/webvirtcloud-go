package web

import (
	"encoding/xml"
	"strings"
)

// blankCacheOptical is an optical drive whose driver cache mode was left empty.
// The list only names the target and never changes the cache mode or ejects
// media. Data disks and optical drives with an explicit cache mode are not listed.
type blankCacheOptical struct {
	Target string
}

// blankCacheOpticalDrives lists cdrom devices whose driver cache attribute is
// empty or missing. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as a blank cache. The result never changes the
// cache mode and never ejects media.
func blankCacheOpticalDrives(domainXML string) []blankCacheOptical {
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Driver struct {
					Cache string `xml:"cache,attr"`
				} `xml:"driver"`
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
	var out []blankCacheOptical
	for _, disk := range domain.Devices.Disks {
		if !strings.EqualFold(strings.TrimSpace(disk.Device), "cdrom") {
			continue
		}
		if strings.TrimSpace(disk.Target.Dev) == "" || strings.TrimSpace(disk.Driver.Cache) != "" {
			continue
		}
		out = append(out, blankCacheOptical{Target: disk.Target.Dev})
	}
	return out
}
