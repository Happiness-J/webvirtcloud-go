package web

import (
	"encoding/xml"
	"strings"
)

// openEventIdxNIC is a virtio NIC whose driver still uses event index.
// Libvirt treats a missing event_idx, and any value other than off, as the
// event index still on. The notice never changes the driver.
type openEventIdxNIC struct {
	MAC      string
	EventIdx string
}

func virtioNICsWithoutEventIdxOff(domainXML string) []openEventIdxNIC {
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
				Driver struct {
					EventIdx string `xml:"event_idx,attr"`
				} `xml:"driver"`
			} `xml:"interface"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []openEventIdxNIC
	for _, iface := range domain.Devices.Interfaces {
		if strings.ToLower(strings.TrimSpace(iface.Model.Type)) != "virtio" {
			continue
		}
		value := strings.ToLower(strings.TrimSpace(iface.Driver.EventIdx))
		if value == "off" {
			continue
		}
		out = append(out, openEventIdxNIC{
			MAC:      strings.ToLower(strings.TrimSpace(iface.MAC.Address)),
			EventIdx: value,
		})
	}
	return out
}

// splitRingNIC is a virtio NIC whose driver queue still uses a split ring.
// Libvirt treats a missing packed attribute, and any value other than on, as
// the default split virtqueue. The notice never changes the queue.
type splitRingNIC struct {
	MAC    string
	Packed string
}

// virtioNICsWithoutPackedOn lists virtio NICs whose driver packed attribute
// is not on. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as a split ring. The result never changes a queue.
// Non-virtio NICs are not listed.
func virtioNICsWithoutPackedOn(domainXML string) []splitRingNIC {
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
				Driver struct {
					Packed string `xml:"packed,attr"`
				} `xml:"driver"`
			} `xml:"interface"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []splitRingNIC
	for _, iface := range domain.Devices.Interfaces {
		if strings.ToLower(strings.TrimSpace(iface.Model.Type)) != "virtio" {
			continue
		}
		value := strings.ToLower(strings.TrimSpace(iface.Driver.Packed))
		if value == "on" {
			continue
		}
		out = append(out, splitRingNIC{
			MAC:    strings.ToLower(strings.TrimSpace(iface.MAC.Address)),
			Packed: value,
		})
	}
	return out
}

// unnumberedIOThreadNIC is a virtio NIC whose driver does not name an
// IOThread. A domain-wide IOThread count, or a numbered disk, does not assign
// the NIC. The notice never adds a thread. Non-virtio NICs are not listed.
type unnumberedIOThreadNIC struct {
	MAC string
}

// virtioNICsWithoutIOThread lists virtio NICs whose driver iothread attribute
// is blank or zero. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as a missing thread. The result never adds a
// thread.
func virtioNICsWithoutIOThread(domainXML string) []unnumberedIOThreadNIC {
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
				Driver struct {
					IOThread string `xml:"iothread,attr"`
				} `xml:"driver"`
			} `xml:"interface"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []unnumberedIOThreadNIC
	for _, iface := range domain.Devices.Interfaces {
		if strings.ToLower(strings.TrimSpace(iface.Model.Type)) != "virtio" {
			continue
		}
		thread := strings.TrimSpace(iface.Driver.IOThread)
		if thread != "" && thread != "0" {
			continue
		}
		out = append(out, unnumberedIOThreadNIC{
			MAC: strings.ToLower(strings.TrimSpace(iface.MAC.Address)),
		})
	}
	return out
}

// sharedPageNIC is a virtio NIC whose queues still share one descriptor
// page set. Libvirt treats a missing page_per_vq attribute, and any value
// other than on, as the default shared pages. The notice never changes the
// queue.
type sharedPageNIC struct {
	MAC       string
	PagePerVQ string
}

// virtioNICsWithoutPagePerVQ lists virtio NICs whose driver page_per_vq
// attribute is not on. A definition that cannot be parsed is not marked, so
// a lookup failure is not shown as shared pages. The result never changes a
// queue. Non-virtio NICs are not listed.
func virtioNICsWithoutPagePerVQ(domainXML string) []sharedPageNIC {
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
				Driver struct {
					PagePerVQ string `xml:"page_per_vq,attr"`
				} `xml:"driver"`
			} `xml:"interface"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []sharedPageNIC
	for _, iface := range domain.Devices.Interfaces {
		if strings.ToLower(strings.TrimSpace(iface.Model.Type)) != "virtio" {
			continue
		}
		value := strings.ToLower(strings.TrimSpace(iface.Driver.PagePerVQ))
		if value == "on" {
			continue
		}
		out = append(out, sharedPageNIC{
			MAC:       strings.ToLower(strings.TrimSpace(iface.MAC.Address)),
			PagePerVQ: value,
		})
	}
	return out
}

// defaultDepthNIC is a virtio NIC whose descriptor ring still uses the
// default depth. Libvirt treats a missing queue_size attribute as that
// default. The notice never changes the queue.
type defaultDepthNIC struct {
	MAC       string
	QueueSize string
}

// virtioNICsWithoutQueueSize lists virtio NICs whose driver queue_size
// attribute is empty. A definition that cannot be parsed is not marked, so
// a lookup failure is not shown as a default depth. The result never changes
// a queue. Non-virtio NICs are not listed. A filled value, including one
// that is not a number, is left as written.
func virtioNICsWithoutQueueSize(domainXML string) []defaultDepthNIC {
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
				Driver struct {
					QueueSize string `xml:"queue_size,attr"`
				} `xml:"driver"`
			} `xml:"interface"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []defaultDepthNIC
	for _, iface := range domain.Devices.Interfaces {
		if strings.ToLower(strings.TrimSpace(iface.Model.Type)) != "virtio" {
			continue
		}
		value := strings.TrimSpace(iface.Driver.QueueSize)
		if value != "" {
			continue
		}
		out = append(out, defaultDepthNIC{
			MAC: strings.ToLower(strings.TrimSpace(iface.MAC.Address)),
		})
	}
	return out
}

// defaultRXDepthNIC is a virtio NIC whose receive ring still uses the
// default depth. Libvirt treats a missing rx_queue_size attribute as that
// default. A shared queue_size does not fill the receive ring. The notice
// never changes the queue.
type defaultRXDepthNIC struct {
	MAC         string
	RXQueueSize string
}

// virtioNICsWithoutRXQueueSize lists virtio NICs whose driver rx_queue_size
// attribute is empty. A definition that cannot be parsed is not marked, so
// a lookup failure is not shown as a default receive depth. The result never
// changes a queue. Non-virtio NICs are not listed. A filled value, including
// one that is not a number, is left as written. A shared queue_size is not
// treated as a receive-ring depth.
func virtioNICsWithoutRXQueueSize(domainXML string) []defaultRXDepthNIC {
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
				Driver struct {
					RXQueueSize string `xml:"rx_queue_size,attr"`
				} `xml:"driver"`
			} `xml:"interface"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []defaultRXDepthNIC
	for _, iface := range domain.Devices.Interfaces {
		if strings.ToLower(strings.TrimSpace(iface.Model.Type)) != "virtio" {
			continue
		}
		value := strings.TrimSpace(iface.Driver.RXQueueSize)
		if value != "" {
			continue
		}
		out = append(out, defaultRXDepthNIC{
			MAC: strings.ToLower(strings.TrimSpace(iface.MAC.Address)),
		})
	}
	return out
}

// defaultTXDepthNIC is a virtio NIC whose transmit ring still uses the
// default depth. Libvirt treats a missing tx_queue_size attribute as that
// default. A receive rx_queue_size does not fill the transmit ring. The
// notice never changes the queue.
type defaultTXDepthNIC struct {
	MAC         string
	TXQueueSize string
}

// virtioNICsWithoutTXQueueSize lists virtio NICs whose driver tx_queue_size
// attribute is empty. A definition that cannot be parsed is not marked, so
// a lookup failure is not shown as a default transmit depth. The result never
// changes a queue. Non-virtio NICs are not listed. A filled value, including
// one that is not a number, is left as written. A receive rx_queue_size is not
// treated as a transmit-ring depth.
func virtioNICsWithoutTXQueueSize(domainXML string) []defaultTXDepthNIC {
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
				Driver struct {
					TXQueueSize string `xml:"tx_queue_size,attr"`
				} `xml:"driver"`
			} `xml:"interface"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []defaultTXDepthNIC
	for _, iface := range domain.Devices.Interfaces {
		if strings.ToLower(strings.TrimSpace(iface.Model.Type)) != "virtio" {
			continue
		}
		value := strings.TrimSpace(iface.Driver.TXQueueSize)
		if value != "" {
			continue
		}
		out = append(out, defaultTXDepthNIC{
			MAC: strings.ToLower(strings.TrimSpace(iface.MAC.Address)),
		})
	}
	return out
}

// untranslatedNIC is a virtio NIC whose driver does not enable IOMMU
// address translation. Libvirt treats a missing iommu attribute, and any
// value other than on, as translation left off. A guest IOMMU device does
// not turn this driver attribute on. The notice never changes the driver.
type untranslatedNIC struct {
	MAC   string
	IOMMU string
}

// virtioNICsWithoutIOMMU lists virtio NICs whose driver iommu attribute is
// not on. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as translation left off. The result never changes a
// driver. Non-virtio NICs are not listed.
func virtioNICsWithoutIOMMU(domainXML string) []untranslatedNIC {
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
				Driver struct {
					IOMMU string `xml:"iommu,attr"`
				} `xml:"driver"`
			} `xml:"interface"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []untranslatedNIC
	for _, iface := range domain.Devices.Interfaces {
		if strings.ToLower(strings.TrimSpace(iface.Model.Type)) != "virtio" {
			continue
		}
		value := strings.ToLower(strings.TrimSpace(iface.Driver.IOMMU))
		if value == "on" {
			continue
		}
		out = append(out, untranslatedNIC{
			MAC:   strings.ToLower(strings.TrimSpace(iface.MAC.Address)),
			IOMMU: value,
		})
	}
	return out
}

// atsOffNIC is a virtio NIC whose driver leaves PCIe Address Translation
// Services off. Libvirt treats a missing ats attribute, and any value other
// than on, as ATS left off. Offload and queue settings do not turn this
// attribute on. The notice never changes the driver.
type atsOffNIC struct {
	MAC string
	ATS string
}

// virtioNICsWithoutATS lists virtio NICs whose driver ats attribute is not
// on. A definition that cannot be parsed is not marked, so a lookup failure
// is not shown as ATS left off. The result never changes a driver.
// Non-virtio NICs are not listed.
func virtioNICsWithoutATS(domainXML string) []atsOffNIC {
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
				Driver struct {
					ATS string `xml:"ats,attr"`
				} `xml:"driver"`
			} `xml:"interface"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []atsOffNIC
	for _, iface := range domain.Devices.Interfaces {
		if strings.ToLower(strings.TrimSpace(iface.Model.Type)) != "virtio" {
			continue
		}
		value := strings.ToLower(strings.TrimSpace(iface.Driver.ATS))
		if value == "on" {
			continue
		}
		out = append(out, atsOffNIC{
			MAC: strings.ToLower(strings.TrimSpace(iface.MAC.Address)),
			ATS: value,
		})
	}
	return out
}

// rssOffNIC is a virtio NIC whose driver leaves receive-side scaling off.
// Libvirt treats a missing rss attribute, and any value other than on, as
// the multi-queue receive extension left at its default off. Queue depth,
// offload, and host notification do not turn this attribute on. The notice
// never changes the driver.
type rssOffNIC struct {
	MAC string
	RSS string
}

// virtioNICsWithoutRSS lists virtio NICs whose driver rss attribute is not
// on. A definition that cannot be parsed is not marked, so a lookup failure
// is not shown as receive-side scaling left off. The result never changes a
// driver. Non-virtio NICs are not listed. A filled queue depth is not treated
// as rss.
func virtioNICsWithoutRSS(domainXML string) []rssOffNIC {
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
				Driver struct {
					RSS string `xml:"rss,attr"`
				} `xml:"driver"`
			} `xml:"interface"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []rssOffNIC
	for _, iface := range domain.Devices.Interfaces {
		if strings.ToLower(strings.TrimSpace(iface.Model.Type)) != "virtio" {
			continue
		}
		value := strings.ToLower(strings.TrimSpace(iface.Driver.RSS))
		if value == "on" {
			continue
		}
		out = append(out, rssOffNIC{
			MAC: strings.ToLower(strings.TrimSpace(iface.MAC.Address)),
			RSS: value,
		})
	}
	return out
}

// openMergedRxNIC is a virtio NIC whose driver leaves merged receive
// buffers on. Libvirt treats a missing mrg_rxbuf attribute, and any value
// other than off, as merged receive buffers left at the default on. Offload
// does not turn this attribute off. The notice never changes the driver.
type openMergedRxNIC struct {
	MAC      string
	MergedRx string
}

// virtioNICsWithoutMergedRxOff lists virtio NICs whose driver mrg_rxbuf
// attribute is not off. A definition that cannot be parsed is not marked, so
// a lookup failure is not shown as merged receive left on. The result never
// changes a driver. Non-virtio NICs are not listed. Closed offload is not
// treated as mrg_rxbuf.
func virtioNICsWithoutMergedRxOff(domainXML string) []openMergedRxNIC {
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
				Driver struct {
					MergedRx string `xml:"mrg_rxbuf,attr"`
				} `xml:"driver"`
			} `xml:"interface"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []openMergedRxNIC
	for _, iface := range domain.Devices.Interfaces {
		if strings.ToLower(strings.TrimSpace(iface.Model.Type)) != "virtio" {
			continue
		}
		value := strings.ToLower(strings.TrimSpace(iface.Driver.MergedRx))
		if value == "off" {
			continue
		}
		out = append(out, openMergedRxNIC{
			MAC:      strings.ToLower(strings.TrimSpace(iface.MAC.Address)),
			MergedRx: value,
		})
	}
	return out
}

// hashReportOffNIC is a virtio NIC whose driver does not report the
// receive hash to the guest. Libvirt treats a missing rss_hash_report
// attribute, and any value other than on, as hash reporting left at its
// default off. Receive-side scaling, queue depth, and offload do not turn
// this attribute on. The notice never changes the driver.
type hashReportOffNIC struct {
	MAC        string
	HashReport string
}

// virtioNICsWithoutHashReport lists virtio NICs whose driver
// rss_hash_report attribute is not on. A definition that cannot be parsed
// is not marked, so a lookup failure is not shown as hash reporting left
// off. The result never changes a driver. Non-virtio NICs are not listed.
// rss written on is not treated as rss_hash_report.
func virtioNICsWithoutHashReport(domainXML string) []hashReportOffNIC {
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
				Driver struct {
					HashReport string `xml:"rss_hash_report,attr"`
				} `xml:"driver"`
			} `xml:"interface"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []hashReportOffNIC
	for _, iface := range domain.Devices.Interfaces {
		if strings.ToLower(strings.TrimSpace(iface.Model.Type)) != "virtio" {
			continue
		}
		value := strings.ToLower(strings.TrimSpace(iface.Driver.HashReport))
		if value == "on" {
			continue
		}
		out = append(out, hashReportOffNIC{
			MAC:        strings.ToLower(strings.TrimSpace(iface.MAC.Address)),
			HashReport: value,
		})
	}
	return out
}

// defaultHostNotifyNIC is a virtio NIC whose driver does not name a host
// notification path. Libvirt treats a missing or blank host_notify attribute
// as the default notification path. A filled value is left as written. The
// notice never changes the driver. This is separate from event_idx.
type defaultHostNotifyNIC struct {
	MAC string
}

// virtioNICsWithoutHostNotify lists virtio NICs whose driver host_notify
// attribute is missing or blank. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as a default notification path.
// Non-virtio NICs are not listed. The result never changes a driver.
func virtioNICsWithoutHostNotify(domainXML string) []defaultHostNotifyNIC {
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
				Driver struct {
					HostNotify string `xml:"host_notify,attr"`
				} `xml:"driver"`
			} `xml:"interface"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []defaultHostNotifyNIC
	for _, iface := range domain.Devices.Interfaces {
		if strings.ToLower(strings.TrimSpace(iface.Model.Type)) != "virtio" {
			continue
		}
		if strings.TrimSpace(iface.Driver.HostNotify) != "" {
			continue
		}
		out = append(out, defaultHostNotifyNIC{
			MAC: strings.ToLower(strings.TrimSpace(iface.MAC.Address)),
		})
	}
	return out
}
