package web

import (
	"encoding/xml"
	"strings"
)

// missingControllerModel is a controller other than SCSI or USB whose model
// is blank. The controller then keeps the default model. The SCSI and USB
// model notices are separate and do not fill this one. The notice only names
// the controller and never changes it.
type missingControllerModel struct {
	Type  string
	Index string
}

// controllersWithoutModel lists controllers whose type is not scsi or usb
// and whose model is blank. SCSI and USB controllers have their own model
// notices. A known type, index, or address does not count as a model. A
// definition that cannot be parsed, and a guest with no such controller, are
// not marked. The result never changes the controller.
func controllersWithoutModel(domainXML string) []missingControllerModel {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Controllers []struct {
				Type  string `xml:"type,attr"`
				Index string `xml:"index,attr"`
				Model string `xml:"model,attr"`
			} `xml:"controller"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingControllerModel
	for _, controller := range domain.Devices.Controllers {
		kind := strings.ToLower(strings.TrimSpace(controller.Type))
		if kind == "" || kind == "scsi" || kind == "usb" {
			continue
		}
		if strings.TrimSpace(controller.Model) != "" {
			continue
		}
		out = append(out, missingControllerModel{
			Type:  strings.TrimSpace(controller.Type),
			Index: strings.TrimSpace(controller.Index),
		})
	}
	return out
}
