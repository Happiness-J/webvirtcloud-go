package web

import (
	"encoding/xml"
	"strings"
)

// missingBalloonDriverIOMMU is a memory balloon whose driver iommu attribute
// is present but empty or not on or off. The balloon then has no usable
// driver IOMMU switch. A driver that omits iommu is not marked. The balloon
// address notice is separate and is not consulted here. The notice only names
// the model and never changes the balloon.
type missingBalloonDriverIOMMU struct {
	Model string
}

// balloonsWithoutDriverIOMMU lists memory balloons that fill driver iommu
// without on or off. A balloon that omits iommu, and a guest with no memory
// balloon element, are not marked. An address type does not count as the
// IOMMU switch. An iommu attribute on a nested child, or on another device,
// is not this value. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an unusable IOMMU switch. The result never
// changes the balloon and never returns the iommu value.
func balloonsWithoutDriverIOMMU(domainXML string) []missingBalloonDriverIOMMU {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Balloons []struct {
				Model  string `xml:"model,attr"`
				Driver *struct {
					IOMMU *string `xml:"iommu,attr"`
				} `xml:"driver"`
			} `xml:"memballoon"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingBalloonDriverIOMMU
	for _, balloon := range domain.Devices.Balloons {
		if balloon.Driver == nil || balloon.Driver.IOMMU == nil || onOffAttribute(balloon.Driver.IOMMU) {
			continue
		}
		out = append(out, missingBalloonDriverIOMMU{Model: strings.TrimSpace(balloon.Model)})
	}
	return out
}
