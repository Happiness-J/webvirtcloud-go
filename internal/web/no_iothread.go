package web

import "encoding/xml"

// noDedicatedIOThread reports whether a domain has two or more data disks and
// no dedicated IOThread. Optical drives are not counted. The notice never adds
// a thread.
func noDedicatedIOThread(domainXML string) bool {
	var domain struct {
		IOThreads string `xml:"iothreads"`
		Devices   struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Driver struct {
					IOThread string `xml:"iothread,attr"`
				} `xml:"driver"`
				Target struct {
					Dev string `xml:"dev,attr"`
				} `xml:"target"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return false
	}
	if dedicatedIOThreads(domain.IOThreads) {
		return false
	}
	dataDisks := 0
	for _, disk := range domain.Devices.Disks {
		if disk.Device != "disk" || disk.Target.Dev == "" {
			continue
		}
		dataDisks++
		if disk.Driver.IOThread != "" && disk.Driver.IOThread != "0" {
			return false
		}
	}
	return dataDisks >= 2
}

func dedicatedIOThreads(value string) bool {
	count := 0
	for _, char := range value {
		if char < '0' || char > '9' {
			return false
		}
		count = count*10 + int(char-'0')
		if count > 0 {
			return true
		}
	}
	return false
}
