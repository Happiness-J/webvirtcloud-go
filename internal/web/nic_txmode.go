package web

import (
	"encoding/xml"
	"strings"
)

// blankTxModeNIC is a NIC whose driver leaves txmode unset. Without it the
// transmit path keeps the default queueing behaviour. Queue depth, offload,
// and receive-queue depth are different settings and do not fill this one.
// The notice only names the interface and never changes the NIC.
type blankTxModeNIC struct {
	MAC string
}

// nicsWithoutTxMode lists interfaces that already exist but do not fill
// driver txmode. A missing or blank value is marked. A definition that
// cannot be parsed, and a guest with no interface, are not marked. Any model
// is listed, because the backlog asks for every existing NIC rather than
// virtio only. The result never changes a NIC.
func nicsWithoutTxMode(domainXML string) []blankTxModeNIC {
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
					TxMode string `xml:"txmode,attr"`
				} `xml:"driver"`
			} `xml:"interface"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []blankTxModeNIC
	for _, iface := range domain.Devices.Interfaces {
		if strings.TrimSpace(iface.Driver.TxMode) != "" {
			continue
		}
		out = append(out, blankTxModeNIC{
			MAC: strings.ToLower(strings.TrimSpace(iface.MAC.Address)),
		})
	}
	return out
}
