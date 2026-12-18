package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidLaunchSecurityVCEK reports that a readable sev-snp launchSecurity
// element wrote vcek, but the value is empty or not yes or no. An omitted
// vcek attribute, or a type other than sev-snp, is not marked. The launch
// security host data notice is separate and does not fill this one. The
// notice never shows the switch and never changes launch security.
func invalidLaunchSecurityVCEK(domainXML string) bool {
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
				if !ok || !launchSecurityVCEKType(value) {
					continue
				}
				key, present := attrValue(node.Attr, "vcek")
				if present && !yesNoText(key) {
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

func launchSecurityVCEKType(value string) bool {
	return strings.EqualFold(strings.TrimSpace(value), "sev-snp")
}
