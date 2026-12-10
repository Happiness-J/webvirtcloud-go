package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// missingAudioDSPPolicy is one OSS audio device whose dspPolicy attribute is
// present but empty or not an integer. The device then has no usable digital
// signal processing policy. A device that omits dspPolicy is not marked. A
// filled polling switch does not count as a policy. The polling notice is
// separate and is not consulted here. The notice only names the device and
// never changes it.
type missingAudioDSPPolicy struct {
	ID string
}

// audiosWithoutDSPPolicy lists OSS audio devices that fill dspPolicy with a
// blank value or a value that is not an integer. A guest with no audio
// device, and a device that omits dspPolicy, are not marked. dspPolicy on
// another backend, or on an input or output element, is not this policy. A
// definition that cannot be parsed is not marked, so a lookup failure is not
// shown as an invalid policy. The result never changes a device.
func audiosWithoutDSPPolicy(domainXML string) []missingAudioDSPPolicy {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Audios []struct {
				ID        string  `xml:"id,attr"`
				Type      string  `xml:"type,attr"`
				DSPPolicy *string `xml:"dspPolicy,attr"`
			} `xml:"audio"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingAudioDSPPolicy
	for _, audio := range domain.Devices.Audios {
		if !strings.EqualFold(strings.TrimSpace(audio.Type), "oss") || audio.DSPPolicy == nil || integerAttribute(audio.DSPPolicy) {
			continue
		}
		out = append(out, missingAudioDSPPolicy{ID: strings.TrimSpace(audio.ID)})
	}
	return out
}

func integerAttribute(value *string) bool {
	if value == nil {
		return false
	}
	text := strings.TrimSpace(*value)
	if text == "" || text != *value {
		return false
	}
	parsed, err := strconv.ParseInt(text, 10, 32)
	return err == nil && strconv.FormatInt(parsed, 10) == text
}
