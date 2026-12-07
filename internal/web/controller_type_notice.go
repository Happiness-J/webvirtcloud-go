package web

import (
	"encoding/xml"
	"strings"
)

// controllersWithoutType reports that a readable definition has at least one
// controller whose type is not one of the known types. The controller then
// has no type. The SCSI model is a separate notice and is not consulted
// here. A guest with no controller is not marked. A definition that cannot
// be parsed is not marked, so a lookup failure is not shown as a missing
// type. The result never changes the controller.
func controllersWithoutType(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Controllers []struct {
				Type  string `xml:"type,attr"`
				Model string `xml:"model,attr"`
			} `xml:"controller"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Controllers) == 0 {
		return false
	}
	known := map[string]bool{
		"fdc": true, "sata": true, "ccid": true, "scsi": true, "usb": true,
		"pci": true, "ide": true, "virtio-serial": true, "isa": true, "xenbus": true,
	}
	for _, controller := range parsed.Devices.Controllers {
		if !known[strings.ToLower(strings.TrimSpace(controller.Type))] {
			return true
		}
	}
	return false
}
