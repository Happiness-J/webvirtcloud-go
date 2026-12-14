package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// missingIOMMUGranule is an IOMMU whose driver granule element is present
// but whose mode is not host, or whose size is empty or not a positive
// integer, or whose unit is empty or not a known capacity unit. Address
// isolation then has no usable page granule. A driver that omits granule
// is not marked. The IOMMU hardware acceleration notice is separate and is
// not consulted here. The notice only names the model and never changes
// the device.
type missingIOMMUGranule struct {
	Model string
}

// iommusWithoutGranule lists IOMMUs that fill driver granule without a
// usable page granule. A device that omits granule, and a guest with no
// IOMMU, are not marked. Hardware acceleration does not count as the page
// granule. A granule element on a nested child, or on another device, is
// not this value. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an unusable page granule. The result
// never changes the device and never returns the mode, size, or unit.
func iommusWithoutGranule(domainXML string) []missingIOMMUGranule {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			IOMMUs []struct {
				Model  string `xml:"model,attr"`
				Driver *struct {
					Granule *struct {
						Mode *string `xml:"mode,attr"`
						Size *string `xml:"size,attr"`
						Unit *string `xml:"unit,attr"`
					} `xml:"granule"`
				} `xml:"driver"`
			} `xml:"iommu"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingIOMMUGranule
	for _, device := range domain.Devices.IOMMUs {
		if device.Driver == nil || device.Driver.Granule == nil || usableIOMMUGranule(device.Driver.Granule.Mode, device.Driver.Granule.Size, device.Driver.Granule.Unit) {
			continue
		}
		out = append(out, missingIOMMUGranule{Model: strings.TrimSpace(device.Model)})
	}
	return out
}

func usableIOMMUGranule(mode, size, unit *string) bool {
	if mode == nil || strings.ToLower(strings.TrimSpace(*mode)) != "host" {
		return false
	}
	if size == nil || !positiveGranuleSize(*size) {
		return false
	}
	return unit != nil && knownMemoryCapacityUnit(*unit)
}

func positiveGranuleSize(value string) bool {
	number, err := strconv.ParseUint(strings.TrimSpace(value), 10, 64)
	return err == nil && number > 0
}
