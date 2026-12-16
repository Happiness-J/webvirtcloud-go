package web

import (
	"encoding/xml"
	"strings"
)

// missingBalloonDriverATS is a memory balloon whose driver ats attribute is
// present but empty or not on or off. The balloon then has no usable driver
// address translation switch. A driver that omits ats is not marked. The
// balloon driver IOMMU notice is separate and is not consulted here. The
// notice only names the model and never changes the balloon.
type missingBalloonDriverATS struct {
	Model string
}

// balloonsWithoutDriverATS lists memory balloons that fill driver ats without
// on or off. A balloon that omits ats, and a guest with no memory balloon
// element, are not marked. A known driver IOMMU switch does not count as
// address translation. An ats attribute on a nested child, or on another
// device, is not this value. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as an unusable address translation
// switch. The result never changes the balloon and never returns the ats
// value.
func balloonsWithoutDriverATS(domainXML string) []missingBalloonDriverATS {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Balloons []struct {
				Model  string `xml:"model,attr"`
				Driver *struct {
					ATS *string `xml:"ats,attr"`
				} `xml:"driver"`
			} `xml:"memballoon"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingBalloonDriverATS
	for _, balloon := range domain.Devices.Balloons {
		if balloon.Driver == nil || balloon.Driver.ATS == nil || onOffAttribute(balloon.Driver.ATS) {
			continue
		}
		out = append(out, missingBalloonDriverATS{Model: strings.TrimSpace(balloon.Model)})
	}
	return out
}
