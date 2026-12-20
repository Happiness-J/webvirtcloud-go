package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidLaunchSecuritySession reports that a readable sev launchSecurity
// element wrote session, but the value is empty. An omitted session element,
// or a type other than sev, is not marked. The launch security dhCert notice
// is separate and does not fill this one. The notice never shows the
// session and never changes launch security.
func invalidLaunchSecuritySession(domainXML string) bool {
	if strings.TrimSpace(domainXML) == "" {
		return false
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	sev := false
	var sessionText strings.Builder
	reading := false
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return false
		}
		switch node := token.(type) {
		case xml.StartElement:
			stack = append(stack, node.Name.Local)
			if launchSecurityElement(stack) {
				value, ok := attrValue(node.Attr, "type")
				sev = ok && launchSecuritySessionType(value)
			}
			if launchSecuritySessionElement(stack) && sev {
				sessionText.Reset()
				reading = true
			}
		case xml.CharData:
			if reading && launchSecuritySessionElement(stack) {
				sessionText.Write(node)
			}
		case xml.EndElement:
			if reading && launchSecuritySessionElement(stack) {
				if strings.TrimSpace(sessionText.String()) == "" {
					return true
				}
				reading = false
			}
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return false
			}
			stack = stack[:len(stack)-1]
			if len(stack) == 1 && stack[0] == "domain" && node.Name.Local == "launchSecurity" {
				sev = false
			}
		}
	}
	return false
}

func launchSecuritySessionElement(stack []string) bool {
	return len(stack) == 3 && stack[0] == "domain" && stack[1] == "launchSecurity" && stack[2] == "session"
}

func launchSecuritySessionType(value string) bool {
	return strings.EqualFold(strings.TrimSpace(value), "sev")
}
