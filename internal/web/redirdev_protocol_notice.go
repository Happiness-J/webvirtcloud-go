package web

import (
	"encoding/xml"
	"strings"
)

// missingRedirdevProtocol is a USB redirection device that has a protocol
// type but does not set it to raw, telnet, telnets, or tls. An omitted type
// attribute is not marked. The source mode notice is separate and does not
// fill this one. The notice only names the device and never changes it.
type missingRedirdevProtocol struct {
	Label string
}

// redirdevsWithInvalidProtocol lists USB redirection devices whose protocol
// type is present but empty or not raw, telnet, telnets, or tls. A device
// that omits the type attribute is not marked. A known source mode, boot
// order, alias, type, or bus does not count as the protocol. A definition
// that cannot be parsed, and a guest with no such device, are not marked.
// The result never changes the device.
func redirdevsWithInvalidProtocol(domainXML string) []missingRedirdevProtocol {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Redirs []struct {
				Type     string `xml:"type,attr"`
				Bus      string `xml:"bus,attr"`
				Protocol *struct {
					Type string `xml:"type,attr"`
				} `xml:"protocol"`
			} `xml:"redirdev"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	known := map[string]bool{"raw": true, "telnet": true, "telnets": true, "tls": true}
	var out []missingRedirdevProtocol
	for _, redir := range domain.Devices.Redirs {
		if redir.Protocol == nil {
			continue
		}
		value := redir.Protocol.Type
		if value != "" && value == strings.TrimSpace(value) && known[strings.ToLower(value)] {
			continue
		}
		label := strings.TrimSpace(redir.Type)
		if bus := strings.TrimSpace(redir.Bus); bus != "" {
			if label != "" {
				label += " · "
			}
			label += bus
		}
		out = append(out, missingRedirdevProtocol{Label: label})
	}
	return out
}
