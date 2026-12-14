package web

import (
	"encoding/xml"
	"strings"
)

// missingIOMMUAccel is an IOMMU whose driver accel attribute is present
// but empty or not on or off. Address isolation then has no usable
// hardware acceleration switch. A driver that omits accel is not marked.
// The IOMMU PCI bus notice is separate and is not consulted here. The
// notice only names the model and never changes the device.
type missingIOMMUAccel struct {
	Model string
}

// iommusWithoutAccel lists IOMMUs that fill driver accel without on or
// off. A device that omits accel, and a guest with no IOMMU, are not
// marked. A PCI bus number does not count as the acceleration switch. An
// accel attribute on a nested child, or on another device, is not this
// value. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as an unusable acceleration switch. The result
// never changes the device and never returns the accel value.
func iommusWithoutAccel(domainXML string) []missingIOMMUAccel {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			IOMMUs []struct {
				Model  string `xml:"model,attr"`
				Driver *struct {
					Accel *string `xml:"accel,attr"`
				} `xml:"driver"`
			} `xml:"iommu"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingIOMMUAccel
	for _, device := range domain.Devices.IOMMUs {
		if device.Driver == nil || device.Driver.Accel == nil || onOffAttribute(device.Driver.Accel) {
			continue
		}
		out = append(out, missingIOMMUAccel{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
