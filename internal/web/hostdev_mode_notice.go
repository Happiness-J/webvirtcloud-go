package web

import (
	"encoding/xml"
	"strings"
)

// missingHostdevMode is a host device whose mode is not a known attachment
// mode. The device then has no attachment mode. The type notice is separate
// and does not fill this one. The notice only names the device and never
// changes it.
type missingHostdevMode struct {
	Type string
}

// hostdevsWithoutMode lists host devices that already exist but whose mode
// is not subsystem or capabilities. A known type does not count as the mode.
// A definition that cannot be parsed, and a guest with no host device, are
// not marked. The result never changes the device.
func hostdevsWithoutMode(domainXML string) []missingHostdevMode {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			HostDevs []struct {
				Mode string `xml:"mode,attr"`
				Type string `xml:"type,attr"`
			} `xml:"hostdev"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	known := map[string]bool{"subsystem": true, "capabilities": true}
	var out []missingHostdevMode
	for _, hostdev := range domain.Devices.HostDevs {
		if known[strings.ToLower(strings.TrimSpace(hostdev.Mode))] {
			continue
		}
		out = append(out, missingHostdevMode{Type: strings.TrimSpace(hostdev.Type)})
	}
	return out
}
