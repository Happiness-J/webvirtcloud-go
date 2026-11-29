package web

import "encoding/xml"

// untunedDisk is a data disk with no read or write byte limit and no read or
// write IOPS limit. Optical drives are skipped. The list only names the disk
// and never sets a limit.
type untunedDisk struct {
	Target string
	Source string
}

func untunedDisks(domainXML string) []untunedDisk {
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Source struct {
					File string `xml:"file,attr"`
					Dev  string `xml:"dev,attr"`
				} `xml:"source"`
				Target struct {
					Dev string `xml:"dev,attr"`
				} `xml:"target"`
				IOTune struct {
					ReadBytes  int64 `xml:"read_bytes_sec"`
					WriteBytes int64 `xml:"write_bytes_sec"`
					ReadIOPS   int64 `xml:"read_iops_sec"`
					WriteIOPS  int64 `xml:"write_iops_sec"`
				} `xml:"iotune"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []untunedDisk
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "disk" || disk.Target.Dev == "" {
			continue
		}
		tune := disk.IOTune
		if tune.ReadBytes > 0 || tune.WriteBytes > 0 || tune.ReadIOPS > 0 || tune.WriteIOPS > 0 {
			continue
		}
		source := disk.Source.File
		if source == "" {
			source = disk.Source.Dev
		}
		out = append(out, untunedDisk{Target: disk.Target.Dev, Source: source})
	}
	return out
}
