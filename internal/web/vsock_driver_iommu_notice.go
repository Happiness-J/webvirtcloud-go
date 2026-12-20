package web

import (
	"encoding/xml"
	"strings"
)

// missingVsockDriverIOMMU is a vsock device whose driver iommu attribute is
// present but empty or not on or off. The socket then has no usable driver
// IOMMU switch. A driver that omits iommu is not marked. The guest socket
// model notice is separate and is not consulted here. The notice only names
// the device and never changes it.
type missingVsockDriverIOMMU struct {
	Label string
}

// vsocksWithoutDriverIOMMU lists vsock devices that fill driver iommu without
// on or off. A device that omits iommu, and a guest with no vsock, are not
// marked. A known model does not count as the IOMMU switch. An iommu
// attribute on a nested child, or on another device, is not this value. A
// definition that cannot be parsed is not marked, so a lookup failure is not
// shown as an unusable IOMMU switch. The result never changes the device and
// never returns the iommu value.
func vsocksWithoutDriverIOMMU(domainXML string) []missingVsockDriverIOMMU {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			VSocks []struct {
				Driver *struct {
					IOMMU *string `xml:"iommu,attr"`
				} `xml:"driver"`
			} `xml:"vsock"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingVsockDriverIOMMU
	for _, device := range domain.Devices.VSocks {
		if device.Driver == nil || device.Driver.IOMMU == nil || onOffAttribute(device.Driver.IOMMU) {
			continue
		}
		out = append(out, missingVsockDriverIOMMU{})
	}
	return out
}
