package web

import (
	"encoding/xml"
	"strings"
)

// missingNICBootOrder is an interface that has a boot element but does not
// give it a positive integer order. The NIC then has no usable boot order.
// An omitted boot element is not marked. The NIC model is separate and does
// not fill this one. The notice only names the interface and never changes it.
type missingNICBootOrder struct {
	Label string
}

// nicsWithInvalidBootOrder lists interfaces whose boot element is present but
// whose order is empty or not a positive integer. An interface that omits
// boot is not marked. A known MAC, model, or connection type does not count
// as the order. A boot element on another device is not this value. A
// definition that cannot be parsed, and a guest with no interface, are not
// marked. The result never changes the NIC.
func nicsWithInvalidBootOrder(domainXML string) []missingNICBootOrder {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Interfaces []struct {
				Type  string `xml:"type,attr"`
				MAC   struct {
					Address string `xml:"address,attr"`
				} `xml:"mac"`
				Model struct {
					Type string `xml:"type,attr"`
				} `xml:"model"`
				Boot *struct {
					Order string `xml:"order,attr"`
				} `xml:"boot"`
			} `xml:"interface"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingNICBootOrder
	for _, iface := range domain.Devices.Interfaces {
		if iface.Boot == nil || positiveBootOrder(iface.Boot.Order) {
			continue
		}
		label := strings.TrimSpace(iface.MAC.Address)
		if label == "" {
			label = strings.TrimSpace(iface.Model.Type)
		}
		if label == "" {
			label = strings.TrimSpace(iface.Type)
		}
		out = append(out, missingNICBootOrder{Label: label})
	}
	return out
}
