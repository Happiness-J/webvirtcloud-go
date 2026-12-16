package web

import (
	"encoding/xml"
	"strings"
)

// missingBalloonDriverPacked is a memory balloon whose driver packed attribute is
// present but empty or not on or off. The balloon then has no usable packed
// virtqueue switch. A driver that omits packed is not marked. The balloon
// driver address translation notice is separate and is not consulted here.
// The notice only names the model and never changes the balloon.
type missingBalloonDriverPacked struct {
	Model string
}

// balloonsWithoutDriverPacked lists memory balloons that fill driver packed without
// on or off. A balloon that omits packed, and a guest with no memory balloon
// element, are not marked. A known driver address translation switch does not
// count as packed virtqueues. A packed attribute on a nested child, or on
// another device, is not this value. A definition that cannot be parsed is
// not marked, so a lookup failure is not shown as an unusable packed
// virtqueue switch. The result never changes the balloon and never returns
// the packed value.
func balloonsWithoutDriverPacked(domainXML string) []missingBalloonDriverPacked {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Balloons []struct {
				Model  string `xml:"model,attr"`
				Driver *struct {
					Packed *string `xml:"packed,attr"`
				} `xml:"driver"`
			} `xml:"memballoon"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingBalloonDriverPacked
	for _, balloon := range domain.Devices.Balloons {
		if balloon.Driver == nil || balloon.Driver.Packed == nil || onOffAttribute(balloon.Driver.Packed) {
			continue
		}
		out = append(out, missingBalloonDriverPacked{Model: strings.TrimSpace(balloon.Model)})
	}
	return out
}
