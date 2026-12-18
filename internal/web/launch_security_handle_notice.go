package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidLaunchSecurityHandle reports that a readable sev launchSecurity
// element wrote handle, but the value is empty or not a non-negative
// integer. An omitted handle element, or a type other than sev, is not
// marked. The launch security authorKey notice is separate and does not fill
// this one. The notice never shows the handle and never changes launch
// security.
func invalidLaunchSecurityHandle(domainXML string) bool {
	if strings.TrimSpace(domainXML) == "" {
		return false
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	sev := false
	var handleText strings.Builder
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
				sev = ok && launchSecurityHandleType(value)
			}
			if launchSecurityHandleElement(stack) && sev {
				handleText.Reset()
				reading = true
			}
		case xml.CharData:
			if reading && launchSecurityHandleElement(stack) {
				handleText.Write(node)
			}
		case xml.EndElement:
			if reading && launchSecurityHandleElement(stack) {
				if !launchSecurityNonNegativeInteger(handleText.String()) {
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

func launchSecurityHandleElement(stack []string) bool {
	return len(stack) == 3 && stack[0] == "domain" && stack[1] == "launchSecurity" && stack[2] == "handle"
}

func launchSecurityHandleType(value string) bool {
	return strings.EqualFold(strings.TrimSpace(value), "sev")
}
