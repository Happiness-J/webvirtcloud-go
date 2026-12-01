package web

import (
	"encoding/xml"
	"strings"
)

// blankIODisk is a data disk whose driver IO mode was left empty.
// The list only names the target and never changes the IO mode. Optical
// drives and disks with an explicit io attribute are not listed.
type blankIODisk struct {
	Target string
	Source string
}

// blankWriteErrorDisk is a data disk whose driver write-error policy was left
// empty. The list only names the target and never changes the policy. Optical
// drives and disks with an explicit error_policy are not listed.
type blankWriteErrorDisk struct {
	Target string
	Source string
}

// blankIODisks lists data disks whose driver io attribute is empty or missing.
// A definition that cannot be parsed is not marked, so a lookup failure is not
// shown as a blank IO mode. The result never changes the IO mode.
func blankIODisks(domainXML string) []blankIODisk {
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Driver struct {
					IO string `xml:"io,attr"`
				} `xml:"driver"`
				Source struct {
					File string `xml:"file,attr"`
					Dev  string `xml:"dev,attr"`
				} `xml:"source"`
				Target struct {
					Dev string `xml:"dev,attr"`
				} `xml:"target"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []blankIODisk
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "" && !strings.EqualFold(strings.TrimSpace(disk.Device), "disk") {
			continue
		}
		if strings.TrimSpace(disk.Target.Dev) == "" || strings.TrimSpace(disk.Driver.IO) != "" {
			continue
		}
		source := disk.Source.File
		if source == "" {
			source = disk.Source.Dev
		}
		out = append(out, blankIODisk{Target: disk.Target.Dev, Source: source})
	}
	return out
}

// blankWriteErrorDisks lists data disks whose driver error_policy attribute is
// empty or missing. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as a blank write-error policy. The result never
// changes the policy.
func blankWriteErrorDisks(domainXML string) []blankWriteErrorDisk {
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Driver struct {
					ErrorPolicy string `xml:"error_policy,attr"`
				} `xml:"driver"`
				Source struct {
					File string `xml:"file,attr"`
					Dev  string `xml:"dev,attr"`
				} `xml:"source"`
				Target struct {
					Dev string `xml:"dev,attr"`
				} `xml:"target"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []blankWriteErrorDisk
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "" && !strings.EqualFold(strings.TrimSpace(disk.Device), "disk") {
			continue
		}
		if strings.TrimSpace(disk.Target.Dev) == "" || strings.TrimSpace(disk.Driver.ErrorPolicy) != "" {
			continue
		}
		source := disk.Source.File
		if source == "" {
			source = disk.Source.Dev
		}
		out = append(out, blankWriteErrorDisk{Target: disk.Target.Dev, Source: source})
	}
	return out
}

// blankZeroesDisk is a data disk whose driver zero-detection mode was left
// empty. The list only names the target and never changes the disk. Optical
// drives and disks with an explicit detect_zeroes are not listed.
type blankZeroesDisk struct {
	Target string
	Source string
}

// blankZeroesDisks lists data disks whose driver detect_zeroes attribute is
// empty or missing. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as missing zero detection. The result never
// changes the disk.
func blankZeroesDisks(domainXML string) []blankZeroesDisk {
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Driver struct {
					DetectZeroes string `xml:"detect_zeroes,attr"`
				} `xml:"driver"`
				Source struct {
					File string `xml:"file,attr"`
					Dev  string `xml:"dev,attr"`
				} `xml:"source"`
				Target struct {
					Dev string `xml:"dev,attr"`
				} `xml:"target"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []blankZeroesDisk
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "" && !strings.EqualFold(strings.TrimSpace(disk.Device), "disk") {
			continue
		}
		if strings.TrimSpace(disk.Target.Dev) == "" || strings.TrimSpace(disk.Driver.DetectZeroes) != "" {
			continue
		}
		source := disk.Source.File
		if source == "" {
			source = disk.Source.Dev
		}
		out = append(out, blankZeroesDisk{Target: disk.Target.Dev, Source: source})
	}
	return out
}

// blankStartupDisk is a data disk whose startup policy was left empty.
// The list only names the target and never changes the policy. Optical
// drives and disks with an explicit startupPolicy are not listed.
type blankStartupDisk struct {
	Target string
	Source string
}

// blankStartupDisks lists data disks whose startupPolicy attribute is empty
// or missing. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as a blank startup policy. The result never changes
// the policy.
func blankStartupDisks(domainXML string) []blankStartupDisk {
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Driver struct {
					StartupPolicy string `xml:"startupPolicy,attr"`
				} `xml:"driver"`
				Source struct {
					File          string `xml:"file,attr"`
					Dev           string `xml:"dev,attr"`
					StartupPolicy string `xml:"startupPolicy,attr"`
				} `xml:"source"`
				Target struct {
					Dev string `xml:"dev,attr"`
				} `xml:"target"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []blankStartupDisk
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "" && !strings.EqualFold(strings.TrimSpace(disk.Device), "disk") {
			continue
		}
		if strings.TrimSpace(disk.Target.Dev) == "" {
			continue
		}
		policy := strings.TrimSpace(disk.Source.StartupPolicy)
		if policy == "" {
			policy = strings.TrimSpace(disk.Driver.StartupPolicy)
		}
		if policy != "" {
			continue
		}
		source := disk.Source.File
		if source == "" {
			source = disk.Source.Dev
		}
		out = append(out, blankStartupDisk{Target: disk.Target.Dev, Source: source})
	}
	return out
}

// blankCopyOnReadDisk is a data disk whose copy-on-read mode was left empty.
// The list only names the target and never changes the disk. Optical drives
// and disks with an explicit copy_on_read are not listed.
type blankCopyOnReadDisk struct {
	Target string
	Source string
}

// blankCopyOnReadDisks lists data disks whose driver copy_on_read attribute is
// empty or missing. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as a blank copy-on-read mode. The result never
// changes the disk.
func blankCopyOnReadDisks(domainXML string) []blankCopyOnReadDisk {
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Driver struct {
					CopyOnRead string `xml:"copy_on_read,attr"`
				} `xml:"driver"`
				Source struct {
					File string `xml:"file,attr"`
					Dev  string `xml:"dev,attr"`
				} `xml:"source"`
				Target struct {
					Dev string `xml:"dev,attr"`
				} `xml:"target"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []blankCopyOnReadDisk
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "" && !strings.EqualFold(strings.TrimSpace(disk.Device), "disk") {
			continue
		}
		if strings.TrimSpace(disk.Target.Dev) == "" || strings.TrimSpace(disk.Driver.CopyOnRead) != "" {
			continue
		}
		source := disk.Source.File
		if source == "" {
			source = disk.Source.Dev
		}
		out = append(out, blankCopyOnReadDisk{Target: disk.Target.Dev, Source: source})
	}
	return out
}

// singleQueueVirtioDisk is a virtio data disk whose driver queues are below
// two. Libvirt treats a missing queues attribute as one queue. The notice
// never changes the queue count. Optical drives and non-virtio disks are not
// listed.
type singleQueueVirtioDisk struct {
	Target string
	Source string
	Queues int
}

// singleQueueVirtioDisks lists virtio data disks whose driver queues are
// missing or below two. A definition that cannot be parsed is not marked, so
// a lookup failure is not shown as a single queue. The result never changes
// the disk.
func singleQueueVirtioDisks(domainXML string) []singleQueueVirtioDisk {
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Driver struct {
					Queues int `xml:"queues,attr"`
				} `xml:"driver"`
				Source struct {
					File string `xml:"file,attr"`
					Dev  string `xml:"dev,attr"`
				} `xml:"source"`
				Target struct {
					Dev string `xml:"dev,attr"`
					Bus string `xml:"bus,attr"`
				} `xml:"target"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []singleQueueVirtioDisk
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "" && !strings.EqualFold(strings.TrimSpace(disk.Device), "disk") {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(disk.Target.Bus), "virtio") {
			continue
		}
		if strings.TrimSpace(disk.Target.Dev) == "" {
			continue
		}
		queues := disk.Driver.Queues
		if queues <= 0 {
			queues = 1
		}
		if queues >= 2 {
			continue
		}
		source := disk.Source.File
		if source == "" {
			source = disk.Source.Dev
		}
		out = append(out, singleQueueVirtioDisk{Target: disk.Target.Dev, Source: source, Queues: queues})
	}
	return out
}

// unnumberedIOThreadDisk is a virtio data disk whose driver does not name an
// IOThread. A domain-wide IOThread count does not assign a disk. The notice
// never adds a thread. Optical drives and non-virtio disks are not listed.
type unnumberedIOThreadDisk struct {
	Target string
	Source string
}

// virtioDisksWithoutIOThread lists virtio data disks whose driver iothread
// attribute is blank or zero. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as a missing thread. The result
// never adds a thread.
func virtioDisksWithoutIOThread(domainXML string) []unnumberedIOThreadDisk {
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Driver struct {
					IOThread string `xml:"iothread,attr"`
				} `xml:"driver"`
				Source struct {
					File string `xml:"file,attr"`
					Dev  string `xml:"dev,attr"`
				} `xml:"source"`
				Target struct {
					Dev string `xml:"dev,attr"`
					Bus string `xml:"bus,attr"`
				} `xml:"target"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []unnumberedIOThreadDisk
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "" && !strings.EqualFold(strings.TrimSpace(disk.Device), "disk") {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(disk.Target.Bus), "virtio") {
			continue
		}
		if strings.TrimSpace(disk.Target.Dev) == "" {
			continue
		}
		thread := strings.TrimSpace(disk.Driver.IOThread)
		if thread != "" && thread != "0" {
			continue
		}
		source := disk.Source.File
		if source == "" {
			source = disk.Source.Dev
		}
		out = append(out, unnumberedIOThreadDisk{Target: disk.Target.Dev, Source: source})
	}
	return out
}

// openIOEventFDDisk is a virtio data disk whose driver still uses an event
// file descriptor. Libvirt treats a missing ioeventfd, and any value other
// than off, as the default event path. The notice never changes the disk.
type openIOEventFDDisk struct {
	Target    string
	Source    string
	IOEventFD string
}

// virtioDisksWithoutIOEventFDOff lists virtio data disks whose driver
// ioeventfd attribute is not off. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as an open event descriptor. The
// result never changes a disk. Optical drives and non-virtio disks are not
// listed.
func virtioDisksWithoutIOEventFDOff(domainXML string) []openIOEventFDDisk {
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Driver struct {
					IOEventFD string `xml:"ioeventfd,attr"`
				} `xml:"driver"`
				Source struct {
					File string `xml:"file,attr"`
					Dev  string `xml:"dev,attr"`
				} `xml:"source"`
				Target struct {
					Dev string `xml:"dev,attr"`
					Bus string `xml:"bus,attr"`
				} `xml:"target"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []openIOEventFDDisk
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "" && !strings.EqualFold(strings.TrimSpace(disk.Device), "disk") {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(disk.Target.Bus), "virtio") {
			continue
		}
		if strings.TrimSpace(disk.Target.Dev) == "" {
			continue
		}
		value := strings.ToLower(strings.TrimSpace(disk.Driver.IOEventFD))
		if value == "off" {
			continue
		}
		source := disk.Source.File
		if source == "" {
			source = disk.Source.Dev
		}
		out = append(out, openIOEventFDDisk{Target: disk.Target.Dev, Source: source, IOEventFD: value})
	}
	return out
}

// openEventIdxDisk is a virtio data disk whose driver still uses event index.
// Libvirt treats a missing event_idx, and any value other than off, as the
// default event index. The notice never changes the driver. A blank value is
// not the same as turning ioeventfd off.
type openEventIdxDisk struct {
	Target   string
	Source   string
	EventIdx string
}

// virtioDisksWithoutEventIdxOff lists virtio data disks whose driver
// event_idx attribute is not off. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as an open event index. The result
// never changes a driver. Optical drives and non-virtio disks are not listed.
func virtioDisksWithoutEventIdxOff(domainXML string) []openEventIdxDisk {
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Driver struct {
					EventIdx string `xml:"event_idx,attr"`
				} `xml:"driver"`
				Source struct {
					File string `xml:"file,attr"`
					Dev  string `xml:"dev,attr"`
				} `xml:"source"`
				Target struct {
					Dev string `xml:"dev,attr"`
					Bus string `xml:"bus,attr"`
				} `xml:"target"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []openEventIdxDisk
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "" && !strings.EqualFold(strings.TrimSpace(disk.Device), "disk") {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(disk.Target.Bus), "virtio") {
			continue
		}
		if strings.TrimSpace(disk.Target.Dev) == "" {
			continue
		}
		value := strings.ToLower(strings.TrimSpace(disk.Driver.EventIdx))
		if value == "off" {
			continue
		}
		source := disk.Source.File
		if source == "" {
			source = disk.Source.Dev
		}
		out = append(out, openEventIdxDisk{Target: disk.Target.Dev, Source: source, EventIdx: value})
	}
	return out
}

// splitRingDisk is a virtio data disk whose driver queue still uses a split
// ring. Libvirt treats a missing packed attribute, and any value other than
// on, as the default split virtqueue. The notice never changes the queue.
type splitRingDisk struct {
	Target string
	Source string
	Packed string
}

// virtioDisksWithoutPackedOn lists virtio data disks whose driver packed
// attribute is not on. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as a split ring. The result never changes a
// queue. Optical drives and non-virtio disks are not listed.
func virtioDisksWithoutPackedOn(domainXML string) []splitRingDisk {
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Driver struct {
					Packed string `xml:"packed,attr"`
				} `xml:"driver"`
				Source struct {
					File string `xml:"file,attr"`
					Dev  string `xml:"dev,attr"`
				} `xml:"source"`
				Target struct {
					Dev string `xml:"dev,attr"`
					Bus string `xml:"bus,attr"`
				} `xml:"target"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []splitRingDisk
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "" && !strings.EqualFold(strings.TrimSpace(disk.Device), "disk") {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(disk.Target.Bus), "virtio") {
			continue
		}
		if strings.TrimSpace(disk.Target.Dev) == "" {
			continue
		}
		value := strings.ToLower(strings.TrimSpace(disk.Driver.Packed))
		if value == "on" {
			continue
		}
		source := disk.Source.File
		if source == "" {
			source = disk.Source.Dev
		}
		out = append(out, splitRingDisk{Target: disk.Target.Dev, Source: source, Packed: value})
	}
	return out
}

// sharedPageDisk is a virtio data disk whose queues still share one
// descriptor page set. Libvirt treats a missing page_per_vq attribute, and
// any value other than on, as the default shared pages. The notice never
// changes the queue.
type sharedPageDisk struct {
	Target    string
	Source    string
	PagePerVQ string
}

// virtioDisksWithoutPagePerVQ lists virtio data disks whose driver
// page_per_vq attribute is not on. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as shared pages. The result never
// changes a queue. Optical drives and non-virtio disks are not listed.
func virtioDisksWithoutPagePerVQ(domainXML string) []sharedPageDisk {
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Driver struct {
					PagePerVQ string `xml:"page_per_vq,attr"`
				} `xml:"driver"`
				Source struct {
					File string `xml:"file,attr"`
					Dev  string `xml:"dev,attr"`
				} `xml:"source"`
				Target struct {
					Dev string `xml:"dev,attr"`
					Bus string `xml:"bus,attr"`
				} `xml:"target"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []sharedPageDisk
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "" && !strings.EqualFold(strings.TrimSpace(disk.Device), "disk") {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(disk.Target.Bus), "virtio") {
			continue
		}
		if strings.TrimSpace(disk.Target.Dev) == "" {
			continue
		}
		value := strings.ToLower(strings.TrimSpace(disk.Driver.PagePerVQ))
		if value == "on" {
			continue
		}
		source := disk.Source.File
		if source == "" {
			source = disk.Source.Dev
		}
		out = append(out, sharedPageDisk{Target: disk.Target.Dev, Source: source, PagePerVQ: value})
	}
	return out
}

// defaultDepthDisk is a virtio data disk whose descriptor ring still uses
// the default depth. Libvirt treats a missing queue_size attribute as that
// default. The notice never changes the queue.
type defaultDepthDisk struct {
	Target    string
	Source    string
	QueueSize string
}

// virtioDisksWithoutQueueSize lists virtio data disks whose driver
// queue_size attribute is empty. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as a default depth. The result
// never changes a queue. Optical drives and non-virtio disks are not listed.
// A filled value, including one that is not a number, is left as written.
func virtioDisksWithoutQueueSize(domainXML string) []defaultDepthDisk {
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Driver struct {
					QueueSize string `xml:"queue_size,attr"`
				} `xml:"driver"`
				Source struct {
					File string `xml:"file,attr"`
					Dev  string `xml:"dev,attr"`
				} `xml:"source"`
				Target struct {
					Dev string `xml:"dev,attr"`
					Bus string `xml:"bus,attr"`
				} `xml:"target"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []defaultDepthDisk
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "" && !strings.EqualFold(strings.TrimSpace(disk.Device), "disk") {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(disk.Target.Bus), "virtio") {
			continue
		}
		if strings.TrimSpace(disk.Target.Dev) == "" {
			continue
		}
		value := strings.TrimSpace(disk.Driver.QueueSize)
		if value != "" {
			continue
		}
		source := disk.Source.File
		if source == "" {
			source = disk.Source.Dev
		}
		out = append(out, defaultDepthDisk{Target: disk.Target.Dev, Source: source})
	}
	return out
}

// untranslatedDisk is a virtio data disk whose driver does not enable
// IOMMU address translation. Libvirt treats a missing iommu attribute, and
// any value other than on, as translation left off. A guest IOMMU device
// does not turn this driver attribute on. The notice never changes the
// driver.
type untranslatedDisk struct {
	Target string
	Source string
	IOMMU  string
}

// virtioDisksWithoutIOMMU lists virtio data disks whose driver iommu
// attribute is not on. A definition that cannot be parsed is not marked, so
// a lookup failure is not shown as translation left off. The result never
// changes a driver. Optical drives and non-virtio disks are not listed.
func virtioDisksWithoutIOMMU(domainXML string) []untranslatedDisk {
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Driver struct {
					IOMMU string `xml:"iommu,attr"`
				} `xml:"driver"`
				Source struct {
					File string `xml:"file,attr"`
					Dev  string `xml:"dev,attr"`
				} `xml:"source"`
				Target struct {
					Dev string `xml:"dev,attr"`
					Bus string `xml:"bus,attr"`
				} `xml:"target"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []untranslatedDisk
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "" && !strings.EqualFold(strings.TrimSpace(disk.Device), "disk") {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(disk.Target.Bus), "virtio") {
			continue
		}
		if strings.TrimSpace(disk.Target.Dev) == "" {
			continue
		}
		value := strings.ToLower(strings.TrimSpace(disk.Driver.IOMMU))
		if value == "on" {
			continue
		}
		source := disk.Source.File
		if source == "" {
			source = disk.Source.Dev
		}
		out = append(out, untranslatedDisk{Target: disk.Target.Dev, Source: source, IOMMU: value})
	}
	return out
}

// defaultAIODisk is a virtio data disk whose driver left the async mode
// empty. Libvirt treats a missing aio attribute as the default submission
// mode. The IO mode attribute is a separate setting and does not fill this
// one. The notice never changes the driver.
type defaultAIODisk struct {
	Target string
	Source string
}

// virtioDisksWithoutAIO lists virtio data disks whose driver aio attribute
// is empty. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as the default async mode. The result never changes
// a driver. Optical drives and non-virtio disks are not listed. A filled
// value is left as written.
func virtioDisksWithoutAIO(domainXML string) []defaultAIODisk {
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Driver struct {
					AIO string `xml:"aio,attr"`
				} `xml:"driver"`
				Source struct {
					File string `xml:"file,attr"`
					Dev  string `xml:"dev,attr"`
				} `xml:"source"`
				Target struct {
					Dev string `xml:"dev,attr"`
					Bus string `xml:"bus,attr"`
				} `xml:"target"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []defaultAIODisk
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "" && !strings.EqualFold(strings.TrimSpace(disk.Device), "disk") {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(disk.Target.Bus), "virtio") {
			continue
		}
		if strings.TrimSpace(disk.Target.Dev) == "" {
			continue
		}
		if strings.TrimSpace(disk.Driver.AIO) != "" {
			continue
		}
		source := disk.Source.File
		if source == "" {
			source = disk.Source.Dev
		}
		out = append(out, defaultAIODisk{Target: disk.Target.Dev, Source: source})
	}
	return out
}

// atsOffDisk is a virtio data disk whose driver leaves PCIe Address
// Translation Services off. Libvirt treats a missing ats attribute, and any
// value other than on, as ATS left off. IOMMU translation is a separate
// driver attribute and does not turn this one on. The notice never changes
// the driver.
type atsOffDisk struct {
	Target string
	Source string
	ATS    string
}

// virtioDisksWithoutATS lists virtio data disks whose driver ats attribute
// is not on. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as ATS left off. The result never changes a driver.
// Optical drives and non-virtio disks are not listed.
func virtioDisksWithoutATS(domainXML string) []atsOffDisk {
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Driver struct {
					ATS string `xml:"ats,attr"`
				} `xml:"driver"`
				Source struct {
					File string `xml:"file,attr"`
					Dev  string `xml:"dev,attr"`
				} `xml:"source"`
				Target struct {
					Dev string `xml:"dev,attr"`
					Bus string `xml:"bus,attr"`
				} `xml:"target"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []atsOffDisk
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "" && !strings.EqualFold(strings.TrimSpace(disk.Device), "disk") {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(disk.Target.Bus), "virtio") {
			continue
		}
		if strings.TrimSpace(disk.Target.Dev) == "" {
			continue
		}
		value := strings.ToLower(strings.TrimSpace(disk.Driver.ATS))
		if value == "on" {
			continue
		}
		source := disk.Source.File
		if source == "" {
			source = disk.Source.Dev
		}
		out = append(out, atsOffDisk{Target: disk.Target.Dev, Source: source, ATS: value})
	}
	return out
}

// defaultLogicalBlockDisk is a virtio data disk whose blockio left the
// logical block size empty. Libvirt treats a missing logical_block_size
// attribute as the default logical block. The physical block size is a
// separate setting and does not fill this one. The notice never changes
// the block size.
type defaultLogicalBlockDisk struct {
	Target string
	Source string
}

// virtioDisksWithoutLogicalBlock lists virtio data disks whose blockio
// logical_block_size attribute is empty. A definition that cannot be parsed
// is not marked, so a lookup failure is not shown as the default logical
// block. The result never changes a block size. Optical drives and
// non-virtio disks are not listed. A filled value is left as written.
func virtioDisksWithoutLogicalBlock(domainXML string) []defaultLogicalBlockDisk {
	var domain struct {
		Devices struct {
			Disks []struct {
				Device  string `xml:"device,attr"`
				BlockIO struct {
					Logical string `xml:"logical_block_size,attr"`
				} `xml:"blockio"`
				Source struct {
					File string `xml:"file,attr"`
					Dev  string `xml:"dev,attr"`
				} `xml:"source"`
				Target struct {
					Dev string `xml:"dev,attr"`
					Bus string `xml:"bus,attr"`
				} `xml:"target"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []defaultLogicalBlockDisk
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "" && !strings.EqualFold(strings.TrimSpace(disk.Device), "disk") {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(disk.Target.Bus), "virtio") {
			continue
		}
		if strings.TrimSpace(disk.Target.Dev) == "" {
			continue
		}
		if strings.TrimSpace(disk.BlockIO.Logical) != "" {
			continue
		}
		source := disk.Source.File
		if source == "" {
			source = disk.Source.Dev
		}
		out = append(out, defaultLogicalBlockDisk{Target: disk.Target.Dev, Source: source})
	}
	return out
}

// defaultPhysicalBlockDisk is a virtio data disk whose blockio left the
// physical block size empty. Libvirt treats a missing physical_block_size
// attribute as the default physical block. The logical block size is a
// separate setting and does not fill this one. The notice never changes
// the block size.
type defaultPhysicalBlockDisk struct {
	Target string
	Source string
}

// virtioDisksWithoutPhysicalBlock lists virtio data disks whose blockio
// physical_block_size attribute is empty. A definition that cannot be parsed
// is not marked, so a lookup failure is not shown as the default physical
// block. The result never changes a block size. Optical drives and
// non-virtio disks are not listed. A filled value is left as written.
func virtioDisksWithoutPhysicalBlock(domainXML string) []defaultPhysicalBlockDisk {
	var domain struct {
		Devices struct {
			Disks []struct {
				Device  string `xml:"device,attr"`
				BlockIO struct {
					Physical string `xml:"physical_block_size,attr"`
				} `xml:"blockio"`
				Source struct {
					File string `xml:"file,attr"`
					Dev  string `xml:"dev,attr"`
				} `xml:"source"`
				Target struct {
					Dev string `xml:"dev,attr"`
					Bus string `xml:"bus,attr"`
				} `xml:"target"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []defaultPhysicalBlockDisk
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "" && !strings.EqualFold(strings.TrimSpace(disk.Device), "disk") {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(disk.Target.Bus), "virtio") {
			continue
		}
		if strings.TrimSpace(disk.Target.Dev) == "" {
			continue
		}
		if strings.TrimSpace(disk.BlockIO.Physical) != "" {
			continue
		}
		source := disk.Source.File
		if source == "" {
			source = disk.Source.Dev
		}
		out = append(out, defaultPhysicalBlockDisk{Target: disk.Target.Dev, Source: source})
	}
	return out
}

// defaultDiscardGranularityDisk is a virtio data disk whose blockio left the
// discard granularity empty. Libvirt treats a missing discard_granularity
// attribute as the default reclaim size. Whether discard itself is unmap is
// a separate setting and does not fill this one. The notice never changes
// the granularity.
type defaultDiscardGranularityDisk struct {
	Target string
	Source string
}

// virtioDisksWithoutDiscardGranularity lists virtio data disks whose blockio
// discard_granularity attribute is empty. A definition that cannot be parsed
// is not marked, so a lookup failure is not shown as the default granularity.
// The result never changes a granularity. Optical drives and non-virtio disks
// are not listed. A filled value is left as written.
func virtioDisksWithoutDiscardGranularity(domainXML string) []defaultDiscardGranularityDisk {
	var domain struct {
		Devices struct {
			Disks []struct {
				Device  string `xml:"device,attr"`
				BlockIO struct {
					Granularity string `xml:"discard_granularity,attr"`
				} `xml:"blockio"`
				Source struct {
					File string `xml:"file,attr"`
					Dev  string `xml:"dev,attr"`
				} `xml:"source"`
				Target struct {
					Dev string `xml:"dev,attr"`
					Bus string `xml:"bus,attr"`
				} `xml:"target"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []defaultDiscardGranularityDisk
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "" && !strings.EqualFold(strings.TrimSpace(disk.Device), "disk") {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(disk.Target.Bus), "virtio") {
			continue
		}
		if strings.TrimSpace(disk.Target.Dev) == "" {
			continue
		}
		if strings.TrimSpace(disk.BlockIO.Granularity) != "" {
			continue
		}
		source := disk.Source.File
		if source == "" {
			source = disk.Source.Dev
		}
		out = append(out, defaultDiscardGranularityDisk{Target: disk.Target.Dev, Source: source})
	}
	return out
}

// defaultMaxSectorsDisk is a virtio data disk whose driver left the request
// sector cap empty. Libvirt treats a missing max_sectors attribute as the
// default request size. Block sizes, discard granularity, and queue depth are
// separate settings and do not fill this one. The notice never changes the cap.
type defaultMaxSectorsDisk struct {
	Target string
	Source string
}

// virtioDisksWithoutMaxSectors lists virtio data disks whose driver
// max_sectors attribute is empty. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as the default sector cap. The
// result never changes a cap. Optical drives and non-virtio disks are not
// listed. A filled value is left as written.
func virtioDisksWithoutMaxSectors(domainXML string) []defaultMaxSectorsDisk {
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Driver struct {
					MaxSectors string `xml:"max_sectors,attr"`
				} `xml:"driver"`
				Source struct {
					File string `xml:"file,attr"`
					Dev  string `xml:"dev,attr"`
				} `xml:"source"`
				Target struct {
					Dev string `xml:"dev,attr"`
					Bus string `xml:"bus,attr"`
				} `xml:"target"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []defaultMaxSectorsDisk
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "" && !strings.EqualFold(strings.TrimSpace(disk.Device), "disk") {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(disk.Target.Bus), "virtio") {
			continue
		}
		if strings.TrimSpace(disk.Target.Dev) == "" {
			continue
		}
		if strings.TrimSpace(disk.Driver.MaxSectors) != "" {
			continue
		}
		source := disk.Source.File
		if source == "" {
			source = disk.Source.Dev
		}
		out = append(out, defaultMaxSectorsDisk{Target: disk.Target.Dev, Source: source})
	}
	return out
}

// defaultMaxTransferDisk is a virtio data disk whose driver left the request
// byte size empty. Libvirt treats a missing max_transfer attribute as the
// default transfer size. The sector cap, block sizes, and queue depth are
// separate settings and do not fill this one. The notice never changes the size.
type defaultMaxTransferDisk struct {
	Target string
	Source string
}

// virtioDisksWithoutMaxTransfer lists virtio data disks whose driver
// max_transfer attribute is empty. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as a missing request size. The
// result never changes a size. Optical drives and non-virtio disks are not
// listed. A filled value is left as written.
func virtioDisksWithoutMaxTransfer(domainXML string) []defaultMaxTransferDisk {
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Driver struct {
					MaxTransfer string `xml:"max_transfer,attr"`
				} `xml:"driver"`
				Source struct {
					File string `xml:"file,attr"`
					Dev  string `xml:"dev,attr"`
				} `xml:"source"`
				Target struct {
					Dev string `xml:"dev,attr"`
					Bus string `xml:"bus,attr"`
				} `xml:"target"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []defaultMaxTransferDisk
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "" && !strings.EqualFold(strings.TrimSpace(disk.Device), "disk") {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(disk.Target.Bus), "virtio") {
			continue
		}
		if strings.TrimSpace(disk.Target.Dev) == "" {
			continue
		}
		if strings.TrimSpace(disk.Driver.MaxTransfer) != "" {
			continue
		}
		source := disk.Source.File
		if source == "" {
			source = disk.Source.Dev
		}
		out = append(out, defaultMaxTransferDisk{Target: disk.Target.Dev, Source: source})
	}
	return out
}

// defaultLogicalSectorDisk is a virtio data disk whose driver left the
// logical sector size empty. Libvirt treats a missing logical_sector_size
// attribute as the default logical sector. Logical and physical block sizes
// are separate settings and do not fill this one. The notice never changes
// the sector size.
type defaultLogicalSectorDisk struct {
	Target string
	Source string
}

// virtioDisksWithoutLogicalSector lists virtio data disks whose driver
// logical_sector_size attribute is empty. A definition that cannot be parsed
// is not marked, so a lookup failure is not shown as a missing logical sector.
// The result never changes a sector size. Optical drives and non-virtio disks
// are not listed. A filled value is left as written.
func virtioDisksWithoutLogicalSector(domainXML string) []defaultLogicalSectorDisk {
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Driver struct {
					LogicalSector string `xml:"logical_sector_size,attr"`
				} `xml:"driver"`
				Source struct {
					File string `xml:"file,attr"`
					Dev  string `xml:"dev,attr"`
				} `xml:"source"`
				Target struct {
					Dev string `xml:"dev,attr"`
					Bus string `xml:"bus,attr"`
				} `xml:"target"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []defaultLogicalSectorDisk
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "" && !strings.EqualFold(strings.TrimSpace(disk.Device), "disk") {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(disk.Target.Bus), "virtio") {
			continue
		}
		if strings.TrimSpace(disk.Target.Dev) == "" {
			continue
		}
		if strings.TrimSpace(disk.Driver.LogicalSector) != "" {
			continue
		}
		source := disk.Source.File
		if source == "" {
			source = disk.Source.Dev
		}
		out = append(out, defaultLogicalSectorDisk{Target: disk.Target.Dev, Source: source})
	}
	return out
}
