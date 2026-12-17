package web

import (
	"encoding/xml"
	"strings"
)

// missingHostdevBootOrder is a host device that has a boot element but does
// not give it a positive integer order. The device then has no usable boot
// order. An omitted boot element is not marked. The startup policy is
// separate and does not fill this one. The notice only names the device type
// and never changes the device.
type missingHostdevBootOrder struct {
	Type string
}

// hostdevsWithInvalidBootOrder lists host devices whose boot element is
// present but whose order is empty or not a positive integer. A host device
// that omits boot is not marked. A known startup policy or device type does
// not count as the order. A boot element on another device is not this
// value. A definition that cannot be parsed, and a guest with no host
// device, are not marked. The result never changes the device.
func hostdevsWithInvalidBootOrder(domainXML string) []missingHostdevBootOrder {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Hostdevs []struct {
				Type string `xml:"type,attr"`
				Boot *struct {
					Order string `xml:"order,attr"`
				} `xml:"boot"`
			} `xml:"hostdev"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingHostdevBootOrder
	for _, hostdev := range domain.Devices.Hostdevs {
		if hostdev.Boot == nil || positiveBootOrder(hostdev.Boot.Order) {
			continue
		}
		out = append(out, missingHostdevBootOrder{Type: strings.TrimSpace(hostdev.Type)})
	}
	return out
}
