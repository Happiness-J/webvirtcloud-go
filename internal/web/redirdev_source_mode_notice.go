package web

import (
	"encoding/xml"
	"strings"
)

// missingRedirdevSourceMode is a USB redirection device that has a source
// element but does not give it a bind, connect, or server mode. An omitted
// source element is not marked. The boot order notice is separate and does
// not fill this one. The notice only names the device and never changes it.
type missingRedirdevSourceMode struct {
	Label string
}

// redirdevsWithInvalidSourceMode lists USB redirection devices whose source
// element is present but whose mode is empty or not bind, connect, or server.
// A device that omits source is not marked. A known boot order, alias, type,
// or bus does not count as the mode. A definition that cannot be parsed, and
// a guest with no such device, are not marked. The result never changes the
// device.
func redirdevsWithInvalidSourceMode(domainXML string) []missingRedirdevSourceMode {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Redirs []struct {
				Type   string `xml:"type,attr"`
				Bus    string `xml:"bus,attr"`
				Source *struct {
					Mode string `xml:"mode,attr"`
				} `xml:"source"`
			} `xml:"redirdev"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	known := map[string]bool{"bind": true, "connect": true, "server": true}
	var out []missingRedirdevSourceMode
	for _, redir := range domain.Devices.Redirs {
		if redir.Source == nil {
			continue
		}
		mode := redir.Source.Mode
		if mode != "" && mode == strings.TrimSpace(mode) && known[strings.ToLower(mode)] {
			continue
		}
		label := strings.TrimSpace(redir.Type)
		if bus := strings.TrimSpace(redir.Bus); bus != "" {
			if label != "" {
				label += " · "
			}
			label += bus
		}
		out = append(out, missingRedirdevSourceMode{Label: label})
	}
	return out
}
