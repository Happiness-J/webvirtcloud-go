package web

import (
	"encoding/xml"
	"strings"
)

// singleQueueNIC is a virtio NIC whose driver queues are below two. Libvirt
// treats a missing queues attribute as one queue. The notice never changes
// the queue count.
type singleQueueNIC struct {
	MAC    string
	Queues int
}

func singleQueueVirtioNICs(domainXML string) []singleQueueNIC {
	var domain struct {
		Devices struct {
			Interfaces []struct {
				MAC struct {
					Address string `xml:"address,attr"`
				} `xml:"mac"`
				Model struct {
					Type string `xml:"type,attr"`
				} `xml:"model"`
				Driver struct {
					Queues int `xml:"queues,attr"`
				} `xml:"driver"`
			} `xml:"interface"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []singleQueueNIC
	for _, iface := range domain.Devices.Interfaces {
		if strings.ToLower(strings.TrimSpace(iface.Model.Type)) != "virtio" {
			continue
		}
		queues := iface.Driver.Queues
		if queues <= 0 {
			queues = 1
		}
		if queues >= 2 {
			continue
		}
		out = append(out, singleQueueNIC{
			MAC:    strings.ToLower(strings.TrimSpace(iface.MAC.Address)),
			Queues: queues,
		})
	}
	return out
}
