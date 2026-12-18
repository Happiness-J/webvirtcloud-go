package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidLaunchSecurityHostData reports that a readable sev-snp
// launchSecurity element wrote hostData, but the value is empty. An omitted
// hostData element, or a type other than sev-snp, is not marked. The launch
// security id auth notice is separate and does not fill this one.
// The notice never shows the host data and never changes launch security.
func invalidLaunchSecurityHostData(domainXML string) bool {
	if strings.TrimSpace(domainXML) == "" {
		return false
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	snp := false
	var hostDataText strings.Builder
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
				snp = ok && launchSecurityHostDataType(value)
			}
			if launchSecurityHostDataElement(stack) && snp {
				hostDataText.Reset()
				reading = true
			}
		case xml.CharData:
			if reading && launchSecurityHostDataElement(stack) {
				hostDataText.Write(node)
			}
		case xml.EndElement:
			if reading && launchSecurityHostDataElement(stack) {
				if strings.TrimSpace(hostDataText.String()) == "" {
					return true
				}
				reading = false
			}
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return false
			}
			stack = stack[:len(stack)-1]
			if len(stack) == 1 && stack[0] == "domain" && node.Name.Local == "launchSecurity" {
				snp = false
			}
		}
	}
	return false
}

func launchSecurityHostDataElement(stack []string) bool {
	return len(stack) == 3 && stack[0] == "domain" && stack[1] == "launchSecurity" && stack[2] == "hostData"
}

func launchSecurityHostDataType(value string) bool {
	return strings.EqualFold(strings.TrimSpace(value), "sev-snp")
}
