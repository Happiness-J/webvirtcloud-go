package web

import (
	"encoding/xml"
	"strings"
)

// missingControllerDriverIOMMU is a controller that names driver iommu but
// does not set it to on or off. A controller without a driver element, or a
// driver that omits iommu, is not marked. The sector-cap notice is separate
// and does not fill this one. The notice only names the controller and never
// shows or changes the switch.
type missingControllerDriverIOMMU struct {
	Type  string
	Index string
}

// controllersWithoutDriverIOMMU lists controllers whose driver element has an
// iommu attribute that is empty or not on or off. Omitting the attribute,
// omitting the driver, or writing on or off is not marked. A sector cap does
// not count as the IOMMU switch. A definition that cannot be parsed, and a
// guest with no such controller, are not marked. The result never changes the
// controller and never returns the switch value.
func controllersWithoutDriverIOMMU(domainXML string) []missingControllerDriverIOMMU {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Controllers []struct {
				Type   string `xml:"type,attr"`
				Index  string `xml:"index,attr"`
				Driver *struct {
					IOMMU *string `xml:"iommu,attr"`
				} `xml:"driver"`
			} `xml:"controller"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingControllerDriverIOMMU
	for _, controller := range domain.Devices.Controllers {
		if controller.Driver == nil || controller.Driver.IOMMU == nil || onOffAttribute(controller.Driver.IOMMU) {
			continue
		}
		out = append(out, missingControllerDriverIOMMU{
			Type:  strings.TrimSpace(controller.Type),
			Index: strings.TrimSpace(controller.Index),
		})
	}
	return out
}
