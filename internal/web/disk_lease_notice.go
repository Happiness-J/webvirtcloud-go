package web

import (
	"encoding/xml"
	"strings"
)

// leasesWithoutIdentity reports that a readable definition has at least one
// disk lease that does not name both a lockspace and a key. The shared disk
// then has no recognizable lease. A disk serial is a separate notice and is
// not consulted here. A guest with no lease is not marked. A definition that
// cannot be parsed is not marked, so a lookup failure is not shown as a
// missing lease. The result never changes a disk.
func leasesWithoutIdentity(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Leases []struct {
				Lockspace string `xml:"lockspace"`
				Key       string `xml:"key"`
			} `xml:"lease"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Leases) == 0 {
		return false
	}
	for _, lease := range parsed.Devices.Leases {
		if strings.TrimSpace(lease.Lockspace) == "" || strings.TrimSpace(lease.Key) == "" {
			return true
		}
	}
	return false
}
