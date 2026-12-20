package web

import (
	"encoding/xml"
	"strings"
)

// missingBalloonPagePerVQ is a memory balloon whose driver page_per_vq
// attribute is present but empty or not on or off. The balloon then has no
// usable page-per-queue switch. A driver that omits page_per_vq is not
// marked. The balloon driver IOMMU notice is separate and is not consulted
// here. The notice only names the model and never changes the balloon.
type missingBalloonPagePerVQ struct {
	Model string
}

// balloonsWithoutPagePerVQ lists memory balloons that fill driver page_per_vq
// without on or off. A balloon that omits page_per_vq, and a guest with no
// memory balloon element, are not marked. A known driver IOMMU switch does
// not count as the page-per-queue switch. A page_per_vq attribute on a nested
// child, or on another device, is not this value. A definition that cannot
// be parsed is not marked, so a lookup failure is not shown as an unusable
// page-per-queue switch. The result never changes the balloon and never
// returns the page_per_vq value.
func balloonsWithoutPagePerVQ(domainXML string) []missingBalloonPagePerVQ {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Balloons []struct {
				Model  string `xml:"model,attr"`
				Driver *struct {
					PagePerVQ *string `xml:"page_per_vq,attr"`
				} `xml:"driver"`
			} `xml:"memballoon"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingBalloonPagePerVQ
	for _, balloon := range domain.Devices.Balloons {
		if balloon.Driver == nil || balloon.Driver.PagePerVQ == nil || onOffAttribute(balloon.Driver.PagePerVQ) {
			continue
		}
		out = append(out, missingBalloonPagePerVQ{Model: strings.TrimSpace(balloon.Model)})
	}
	return out
}
