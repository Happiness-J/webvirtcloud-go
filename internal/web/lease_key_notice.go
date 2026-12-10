package web

import (
	"encoding/xml"
	"strings"
)

// leasesWithoutKey reports whether a device lease is present but its key is
// blank. The lease then has no recognizable key. A filled lockspace does not
// count as a key. The key value itself is never returned. The disk lease
// notice is separate and is not consulted here. A guest with no lease is not
// marked. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as a missing key. The result never changes a lease.
func leasesWithoutKey(domainXML string) bool {
	if strings.TrimSpace(domainXML) == "" {
		return false
	}
	var domain struct {
		Devices struct {
			Leases []struct {
				Key string `xml:"key"`
			} `xml:"lease"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return false
	}
	for _, lease := range domain.Devices.Leases {
		if strings.TrimSpace(lease.Key) == "" {
			return true
		}
	}
	return false
}
