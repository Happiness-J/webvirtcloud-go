package web

import (
	"encoding/xml"
	"path"
	"strings"
)

// missingRedirdevLog is a USB redirection device that has a log element but
// does not set file to an absolute path. An omitted log element is not
// marked. The protocol notice is separate and does not fill this one. The
// notice only names the device, never shows the path, and never changes it.
type missingRedirdevLog struct {
	Label string
}

// redirdevsWithInvalidLog lists USB redirection devices whose log element is
// present but whose file is empty or not an absolute path. A device that
// omits the log element is not marked. A known protocol, source mode, boot
// order, alias, type, or bus does not count as the log. A definition that
// cannot be parsed, and a guest with no such device, are not marked. The
// result never shows the path and never changes the device.
func redirdevsWithInvalidLog(domainXML string) []missingRedirdevLog {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Redirs []struct {
				Type string `xml:"type,attr"`
				Bus  string `xml:"bus,attr"`
				Log  *struct {
					File string `xml:"file,attr"`
				} `xml:"log"`
			} `xml:"redirdev"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingRedirdevLog
	for _, redir := range domain.Devices.Redirs {
		if redir.Log == nil || absoluteRedirdevLog(redir.Log.File) {
			continue
		}
		label := strings.TrimSpace(redir.Type)
		if bus := strings.TrimSpace(redir.Bus); bus != "" {
			if label != "" {
				label += " · "
			}
			label += bus
		}
		out = append(out, missingRedirdevLog{Label: label})
	}
	return out
}

func absoluteRedirdevLog(value string) bool {
	return value != "" && value == strings.TrimSpace(value) && path.IsAbs(value) && !strings.ContainsAny(value, "\r\n")
}
