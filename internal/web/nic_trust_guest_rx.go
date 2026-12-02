package web

import (
	"encoding/xml"
	"strings"
)

// untrustedGuestRxNIC is a NIC whose driver does not set
// trustGuestRxFilters to yes. QEMU drops guest-programmed receive filters
// unless the host explicitly trusts them. Queue count, receive-side scaling,
// and the host-side MTU are different settings and do not fill this one. The
// notice only names the interface and never changes the NIC.
type untrustedGuestRxNIC struct {
	MAC string
}

// nicsWithoutTrustedGuestRx lists interfaces that already exist but do not
// set driver trustGuestRxFilters to yes. A missing, blank, or other value is
// marked. A definition that cannot be parsed, and a guest with no interface,
// are not marked. Any model is listed, because the backlog asks for every
// existing NIC rather than virtio only. The result never changes a NIC.
func nicsWithoutTrustedGuestRx(domainXML string) []untrustedGuestRxNIC {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Interfaces []struct {
				MAC struct {
					Address string `xml:"address,attr"`
				} `xml:"mac"`
				Driver struct {
					Trust string `xml:"trustGuestRxFilters,attr"`
				} `xml:"driver"`
			} `xml:"interface"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []untrustedGuestRxNIC
	for _, iface := range domain.Devices.Interfaces {
		if strings.EqualFold(strings.TrimSpace(iface.Driver.Trust), "yes") {
			continue
		}
		out = append(out, untrustedGuestRxNIC{
			MAC: strings.ToLower(strings.TrimSpace(iface.MAC.Address)),
		})
	}
	return out
}
