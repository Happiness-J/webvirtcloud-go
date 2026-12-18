package web

import (
	"encoding/xml"
	"io"
	"strings"
	"unicode"
)

// invalidLaunchSecurityPolicy reports that a readable sev or sev-snp
// launchSecurity element wrote policy, but the value is empty or not a
// hexadecimal number. An omitted policy element, or a type other than sev or
// sev-snp, is not marked. The launch security type notice is separate and
// does not fill this one. The notice never shows the policy and never changes
// launch security.
func invalidLaunchSecurityPolicy(domainXML string) bool {
	if strings.TrimSpace(domainXML) == "" {
		return false
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	sev := false
	var policyText strings.Builder
	readingPolicy := false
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
			if launchSecurityPolicyElement(stack) && sev {
				policyText.Reset()
				readingPolicy = true
			}
		case xml.CharData:
			if readingPolicy && launchSecurityPolicyElement(stack) {
				policyText.Write(node)
			}
		case xml.EndElement:
			if readingPolicy && launchSecurityPolicyElement(stack) {
				if !launchSecurityPolicyValue(policyText.String()) {
					return true
				}
				readingPolicy = false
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

func launchSecurityPolicyElement(stack []string) bool {
	return len(stack) == 3 && stack[0] == "domain" && stack[1] == "launchSecurity" && stack[2] == "policy"
}

func launchSecurityPolicyType(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "sev", "sev-snp":
		return true
	default:
		return false
	}
}

func launchSecurityPolicyValue(value string) bool {
	text := strings.TrimSpace(value)
	if text == "" {
		return false
	}
	text = strings.TrimPrefix(strings.ToLower(text), "0x")
	if text == "" {
		return false
	}
	for _, r := range text {
		if !unicode.Is(unicode.ASCII_Hex_Digit, r) {
			return false
		}
	}
	return true
}
