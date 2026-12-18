package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidLaunchSecurityReducedPhysBits reports that a readable sev or sev-snp
// launchSecurity element wrote reducedPhysBits, but the value is empty or not
// a non-negative integer. An omitted reducedPhysBits element, or a type other
// than sev or sev-snp, is not marked. The launch security cbitpos notice is
// separate and does not fill this one. The notice never shows the bit count
// and never changes launch security.
func invalidLaunchSecurityReducedPhysBits(domainXML string) bool {
	if strings.TrimSpace(domainXML) == "" {
		return false
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	sev := false
	var bitsText strings.Builder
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
				sev = ok && launchSecurityPolicyType(value)
			}
			if launchSecurityReducedPhysBitsElement(stack) && sev {
				bitsText.Reset()
				reading = true
			}
		case xml.CharData:
			if reading && launchSecurityReducedPhysBitsElement(stack) {
				bitsText.Write(node)
			}
		case xml.EndElement:
			if reading && launchSecurityReducedPhysBitsElement(stack) {
				if !launchSecurityNonNegativeInteger(bitsText.String()) {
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

func launchSecurityReducedPhysBitsElement(stack []string) bool {
	return len(stack) == 3 && stack[0] == "domain" && stack[1] == "launchSecurity" && stack[2] == "reducedPhysBits"
}
