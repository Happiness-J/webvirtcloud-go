package web

import (
	"encoding/xml"
	"strings"
)

// missingLeaseOffset is a device lease whose target offset is present but
// empty or not a non-negative integer. The lease then has no usable offset.
// A target that omits offset is not marked. A filled lockspace or key does
// not count as an offset. The disk lease notice is separate and is not
// consulted here. The notice only names the lease and never changes it.
type missingLeaseOffset struct {
	Key string
}

// leasesWithoutOffset lists leases that fill target offset with a blank or
// non-integer value. A guest with no lease, and a lease that omits offset,
// are not marked. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an invalid offset. The result never
// changes a lease.
func leasesWithoutOffset(domainXML string) []missingLeaseOffset {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Leases []struct {
				Key    string `xml:"key"`
				Target *struct {
					Offset *string `xml:"offset,attr"`
				} `xml:"target"`
			} `xml:"lease"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingLeaseOffset
	for _, lease := range domain.Devices.Leases {
		if lease.Target == nil || lease.Target.Offset == nil {
			continue
		}
		if nonNegativeIntegerAttr(lease.Target.Offset) {
			continue
		}
		out = append(out, missingLeaseOffset{Key: strings.TrimSpace(lease.Key)})
	}
	return out
}
