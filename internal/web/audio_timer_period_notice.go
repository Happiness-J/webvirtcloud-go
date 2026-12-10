package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// missingAudioTimerPeriod is an audio device whose timerPeriod attribute is
// present but empty or not a non-negative integer. Playback then has no
// usable timer period. An audio device that omits timerPeriod is not marked.
// A filled id does not count as a period. The audio id notice is separate
// and is not consulted here. The notice only names the device and never
// changes it.
type missingAudioTimerPeriod struct {
	ID string
}

// audiosWithoutTimerPeriod lists audio devices that fill timerPeriod with a
// blank or non-integer value. A guest with no audio device, and a device
// that omits timerPeriod, are not marked. A definition that cannot be parsed
// is not marked, so a lookup failure is not shown as an invalid period. The
// result never changes a device.
func audiosWithoutTimerPeriod(domainXML string) []missingAudioTimerPeriod {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Audios []struct {
				ID          string  `xml:"id,attr"`
				TimerPeriod *string `xml:"timerPeriod,attr"`
			} `xml:"audio"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingAudioTimerPeriod
	for _, audio := range domain.Devices.Audios {
		if audio.TimerPeriod == nil {
			continue
		}
		if uint32Attribute(audio.TimerPeriod) {
			continue
		}
		out = append(out, missingAudioTimerPeriod{ID: strings.TrimSpace(audio.ID)})
	}
	return out
}

func uint32Attribute(value *string) bool {
	if value == nil {
		return false
	}
	text := strings.TrimSpace(*value)
	if text == "" || text != *value {
		return false
	}
	parsed, err := strconv.ParseUint(text, 10, 32)
	return err == nil && strconv.FormatUint(parsed, 10) == text
}
