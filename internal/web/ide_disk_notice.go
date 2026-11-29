package web

import (
	"encoding/xml"
	"strings"
)

// ideDiskController is a data disk whose target bus is still IDE. Optical
// drives and floppy devices are not listed. The notice only compares the bus
// and never changes a controller.
type ideDiskController struct {
	Target string
	Bus    string
}

// ideDiskControllers lists data disks whose bus is ide. A missing bus is not
// treated as IDE. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an IDE controller. The result never changes
// a controller.
func ideDiskControllers(xmlText string) []ideDiskController {
	if strings.TrimSpace(xmlText) == "" {
		return nil
	}
	var parsed struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Target struct {
					Dev string `xml:"dev,attr"`
					Bus string `xml:"bus,attr"`
				} `xml:"target"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return nil
	}
	var out []ideDiskController
	for _, disk := range parsed.Devices.Disks {
		if disk.Device != "" && disk.Device != "disk" {
			continue
		}
		bus := strings.ToLower(strings.TrimSpace(disk.Target.Bus))
		if disk.Target.Dev == "" || bus != "ide" {
			continue
		}
		out = append(out, ideDiskController{Target: disk.Target.Dev, Bus: bus})
	}
	return out
}
