package web

import (
	"encoding/xml"
	"strings"
)

// nicModelNotice is a virtual NIC that still uses an emulated model rather
// than virtio. Creation recommends virtio for generic, Linux, and BSD guests.
// The notice never changes a model.
type nicModelNotice struct {
	MAC   string
	Model string
}

var emulatedNICModels = map[string]struct{}{
	"e1000":    {},
	"e1000e":   {},
	"rtl8139":  {},
	"pcnet":    {},
	"ne2k_pci": {},
	"vmxnet3":  {},
}

func emulatedNICs(domainXML string) []nicModelNotice {
	var domain struct {
		Devices struct {
			Interfaces []struct {
				MAC struct {
					Address string `xml:"address,attr"`
				} `xml:"mac"`
				Model struct {
					Type string `xml:"type,attr"`
				} `xml:"model"`
			} `xml:"interface"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []nicModelNotice
	for _, iface := range domain.Devices.Interfaces {
		model := strings.ToLower(strings.TrimSpace(iface.Model.Type))
		if _, emulated := emulatedNICModels[model]; !emulated {
			continue
		}
		out = append(out, nicModelNotice{MAC: strings.ToLower(strings.TrimSpace(iface.MAC.Address)), Model: model})
	}
	return out
}
