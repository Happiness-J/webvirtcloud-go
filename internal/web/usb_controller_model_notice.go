package web

import (
	"encoding/xml"
	"strings"
)

// usbControllersWithoutModel reports that a readable definition has at least
// one USB controller whose model is not one of the known models. The
// controller then uses the default model. The controller type and the SCSI
// controller model are separate notices and are not consulted here. A guest
// with no USB controller is not marked. A definition that cannot be parsed
// is not marked, so a lookup failure is not shown as a missing model. The
// result never changes the controller.
func usbControllersWithoutModel(xmlText string) bool {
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
	known := map[string]bool{
		"piix3-uhci": true, "piix4-uhci": true, "ehci": true,
		"ich9-ehci1": true, "ich9-uhci1": true, "ich9-uhci2": true,
		"ich9-uhci3": true, "vt82c686b-uhci": true, "pci-ohci": true,
		"nec-xhci": true, "none": true, "qusb1": true, "qusb2": true,
		"qemu-xhci": true,
	}
	for _, controller := range parsed.Devices.Controllers {
		if !strings.EqualFold(strings.TrimSpace(controller.Type), "usb") {
			continue
		}
		if !known[strings.ToLower(strings.TrimSpace(controller.Model))] {
			return true
		}
	}
	return false
}
