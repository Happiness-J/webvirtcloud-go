package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidLaunchSecurityMROwnerConfig reports that a readable tdx launchSecurity
// element wrote mrOwnerConfig, but the value is empty. An omitted
// mrOwnerConfig element, or a type other than tdx, is not marked. The launch
// security owner notice is separate and does not fill this one. The notice
// never shows the owner configuration and never changes launch security.
func invalidLaunchSecurityMROwnerConfig(domainXML string) bool {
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
				tdx = ok && launchSecurityMROwnerConfigType(value)
			}
			if launchSecurityMROwnerConfigElement(stack) && tdx {
				configText.Reset()
				reading = true
			}
		case xml.CharData:
			if reading && launchSecurityMROwnerConfigElement(stack) {
				configText.Write(node)
			}
		case xml.EndElement:
			if reading && launchSecurityMROwnerConfigElement(stack) {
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

func launchSecurityMROwnerConfigElement(stack []string) bool {
	return len(stack) == 3 && stack[0] == "domain" && stack[1] == "launchSecurity" && stack[2] == "mrOwnerConfig"
}

func launchSecurityMROwnerConfigType(value string) bool {
	return strings.EqualFold(strings.TrimSpace(value), "tdx")
}
