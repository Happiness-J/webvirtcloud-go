package web

import (
	"encoding/xml"
	"io"
	"strings"
	"unicode"
)

// invalidLaunchSecurityCbitpos reports that a readable sev or sev-snp
// launchSecurity element wrote cbitpos, but the value is empty or not a
// non-negative integer. An omitted cbitpos element, or a type other than sev
// or sev-snp, is not marked. The launch security policy notice is separate
// and does not fill this one. The notice never shows the bit position and
// never changes launch security.
func invalidLaunchSecurityCbitpos(domainXML string) bool {
	if strings.TrimSpace(domainXML) == "" {
		return false
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	sev := false
	var cbitposText strings.Builder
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
			if launchSecurityCbitposElement(stack) && sev {
				cbitposText.Reset()
				reading = true
			}
		case xml.CharData:
			if reading && launchSecurityCbitposElement(stack) {
				cbitposText.Write(node)
			}
		case xml.EndElement:
			if reading && launchSecurityCbitposElement(stack) {
				if !launchSecurityNonNegativeInteger(cbitposText.String()) {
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

func launchSecurityCbitposElement(stack []string) bool {
	return len(stack) == 3 && stack[0] == "domain" && stack[1] == "launchSecurity" && stack[2] == "cbitpos"
}

func launchSecurityNonNegativeInteger(value string) bool {
	text := strings.TrimSpace(value)
	if text == "" {
		return false
	}
	for _, r := range text {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}
