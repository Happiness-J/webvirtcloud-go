package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidLaunchSecurityType reports that a readable launchSecurity element
// wrote a type, but the value is empty or not sev, sev-snp, s390-pv, or tdx.
// An omitted launchSecurity element, or an omitted type attribute, is not
// marked. The performance event notice is separate and does not fill this
// one. The notice never shows the type and never changes launch security.
func invalidLaunchSecurityType(domainXML string) bool {
	if strings.TrimSpace(domainXML) == "" {
		return false
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return false
		}
		if err != nil {
			return false
		}
		switch node := token.(type) {
		case xml.StartElement:
			stack = append(stack, node.Name.Local)
			if launchSecurityElement(stack) {
				value, ok := attrValue(node.Attr, "type")
				if !ok {
					continue
				}
				if !launchSecurityType(value) {
					return true
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return false
			}
			stack = stack[:len(stack)-1]
		}
	}
}

func launchSecurityElement(stack []string) bool {
	return len(stack) == 2 && stack[0] == "domain" && stack[1] == "launchSecurity"
}

func launchSecurityType(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "sev", "sev-snp", "s390-pv", "tdx":
		return true
	default:
		return false
	}
}
