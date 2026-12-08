package web

import (
	"encoding/xml"
	"strings"
)

// missingNICModel is an interface whose model type is not one of the known
// models. The NIC then uses the default model. The connection type and
// bandwidth notices are separate and are not consulted here. The notice
// only names the interface and never changes it.
type missingNICModel struct {
	MAC string
}

// nicsWithoutModel lists interfaces that already exist but do not set a known
// model type. A definition that cannot be parsed, and a guest with no
// interface, are not marked. The result never changes a NIC.
func nicsWithoutModel(domainXML string) []missingNICModel {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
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
	known := map[string]bool{
		"virtio": true, "virtio-transitional": true, "virtio-non-transitional": true,
		"e1000": true, "e1000e": true, "rtl8139": true, "ne2k_pci": true,
		"pcnet": true, "vmxnet3": true, "i82551": true, "i82557b": true,
		"i82559er": true, "igb": true, "netfront": true, "spapr-vlan": true,
		"lan9118": true, "usb-net": true, "virtio-net-pci": true,
	}
	var out []missingNICModel
	for _, iface := range domain.Devices.Interfaces {
		if known[strings.ToLower(strings.TrimSpace(iface.Model.Type))] {
			continue
		}
		out = append(out, missingNICModel{MAC: strings.TrimSpace(iface.MAC.Address)})
	}
	return out
}
