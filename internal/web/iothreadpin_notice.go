package web

import (
	"encoding/xml"
	"strings"
)

// missingIOThreadPin reports that a readable definition has no iothreadpin
// under cputune. Disk IO threads can then run on any host CPU. Emulator
// pins and per-disk IO thread numbers are separate notices and are not
// consulted here. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as a missing pin. The result never changes CPU.
func missingIOThreadPin(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		CPUTune *struct {
			IOThreadPins []struct {
				IOThread string `xml:"iothread,attr"`
				CPUSet   string `xml:"cpuset,attr"`
			} `xml:"iothreadpin"`
		} `xml:"cputune"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.CPUTune == nil {
		return true
	}
	for _, pin := range parsed.CPUTune.IOThreadPins {
		if strings.TrimSpace(pin.IOThread) != "" && strings.TrimSpace(pin.CPUSet) != "" {
			return false
		}
	}
	return true
}
