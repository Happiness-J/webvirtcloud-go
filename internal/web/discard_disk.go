package web

import "encoding/xml"

// discardOffDisk is a data disk whose driver discard is not unmap. Optical
// drives are skipped. The list only names the disk and never changes discard.
type discardOffDisk struct {
	Target string
	Source string
}

func discardOffDisks(domainXML string) []discardOffDisk {
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Driver struct {
					Discard string `xml:"discard,attr"`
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
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []discardOffDisk
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "disk" || disk.Target.Dev == "" {
			continue
		}
		if disk.Driver.Discard == "unmap" {
			continue
		}
		source := disk.Source.File
		if source == "" {
			source = disk.Source.Dev
		}
		out = append(out, discardOffDisk{Target: disk.Target.Dev, Source: source})
	}
	return out
}
