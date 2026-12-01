package web

import (
	"encoding/xml"
	"strings"
)

// missingSMMTSEG reports that a readable definition turns SMM on but does not
// write a tseg size. Left unset, the firmware keeps the default SMM memory
// segment. An SMM feature that is absent or not written as on is not marked,
// so this stays distinct from whether SMM itself is enabled. A definition that
// cannot be parsed is not marked, so a lookup failure is not shown as a
// missing size. The result never changes features.
func missingSMMTSEG(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			SMM *struct {
				State string `xml:"state,attr"`
				TSEG  string `xml:"tseg,attr"`
			} `xml:"smm"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.SMM == nil {
		return false
	}
	if strings.ToLower(strings.TrimSpace(parsed.Features.SMM.State)) != "on" {
		return false
	}
	return strings.TrimSpace(parsed.Features.SMM.TSEG) == ""
}
