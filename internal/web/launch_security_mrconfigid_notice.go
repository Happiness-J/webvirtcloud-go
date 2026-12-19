package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidLaunchSecurityMRConfigID reports that a readable tdx launchSecurity
// element wrote mrConfigId, but the value is empty. An omitted mrConfigId
// element, or a type other than tdx, is not marked. The launch security trust
// domain policy notice is separate and does not fill this one. The notice
// never shows the configuration id and never changes launch security.
func invalidLaunchSecurityMRConfigID(domainXML string) bool {
	if strings.TrimSpace(domainXML) == "" {
		return false
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	tdx := false
	var configText strings.Builder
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
				tdx = ok && launchSecurityMRConfigIDType(value)
			}
			if launchSecurityMRConfigIDElement(stack) && tdx {
				configText.Reset()
				reading = true
			}
		case xml.CharData:
			if reading && launchSecurityMRConfigIDElement(stack) {
				configText.Write(node)
			}
		case xml.EndElement:
			if reading && launchSecurityMRConfigIDElement(stack) {
				if strings.TrimSpace(configText.String()) == "" {
					return true
				}
				reading = false
			}
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return false
			}
			stack = stack[:len(stack)-1]
			if len(stack) == 1 && stack[0] == "domain" && node.Name.Local == "launchSecurity" {
				tdx = false
			}
		}
	}
	return false
}

func launchSecurityMRConfigIDElement(stack []string) bool {
	return len(stack) == 3 && stack[0] == "domain" && stack[1] == "launchSecurity" && stack[2] == "mrConfigId"
}

func launchSecurityMRConfigIDType(value string) bool {
	return strings.EqualFold(strings.TrimSpace(value), "tdx")
}
