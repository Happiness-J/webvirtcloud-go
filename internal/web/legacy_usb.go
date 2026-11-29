package web

import (
	"encoding/xml"
	"strings"
)

// legacyUSBController is one USB controller that still uses the split ICH9
// EHCI or UHCI model. A single qemu-xhci controller is not listed. The notice
// only names the model and never changes a controller.
type legacyUSBController struct {
	Model string
	Index string
}

// legacyUSBControllers lists USB controllers whose model is ich9-ehci or
// ich9-uhci, including the numbered companions ich9-ehci1 and ich9-uhci1.
// qemu-xhci, piix3-uhci, and other models are not marked. A definition that
// cannot be parsed is not marked, so a lookup failure is not shown as a
// legacy controller. The result never changes a controller.
func legacyUSBControllers(xmlText string) []legacyUSBController {
	if strings.TrimSpace(xmlText) == "" {
		return nil
	}
	var parsed struct {
		Devices struct {
			Controllers []struct {
				Type  string `xml:"type,attr"`
				Index string `xml:"index,attr"`
				Model string `xml:"model,attr"`
			} `xml:"controller"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return nil
	}
	var out []legacyUSBController
	for _, controller := range parsed.Devices.Controllers {
		if !strings.EqualFold(strings.TrimSpace(controller.Type), "usb") {
			continue
		}
		model := strings.ToLower(strings.TrimSpace(controller.Model))
		if !strings.HasPrefix(model, "ich9-ehci") && !strings.HasPrefix(model, "ich9-uhci") {
			continue
		}
		out = append(out, legacyUSBController{Model: model, Index: strings.TrimSpace(controller.Index)})
	}
	return out
}
