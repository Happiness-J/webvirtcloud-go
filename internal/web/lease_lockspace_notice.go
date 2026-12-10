package web

import (
	"encoding/xml"
	"strings"
)

// missingLeaseLockspace is a device lease whose lockspace is blank. The lease
// then has no recognizable lock space. A filled key does not count as a
// lockspace. The disk lease notice is separate and is not consulted here.
// The notice only names the lease and never changes it.
type missingLeaseLockspace struct {
	Key string
}

// leasesWithoutLockspace lists leases that do not fill lockspace. A guest
// with no lease is not marked. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as a missing lockspace. The
// result never changes a lease.
func leasesWithoutLockspace(domainXML string) []missingLeaseLockspace {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Leases []struct {
				Lockspace string `xml:"lockspace"`
				Key       string `xml:"key"`
			} `xml:"lease"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingLeaseLockspace
	for _, lease := range domain.Devices.Leases {
		if strings.TrimSpace(lease.Lockspace) != "" {
			continue
		}
		out = append(out, missingLeaseLockspace{Key: strings.TrimSpace(lease.Key)})
	}
	return out
}
