package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidLaunchSecurityTDXPolicy reports that a readable tdx launchSecurity
// element wrote policy, but the value is empty or not a hexadecimal number.
// An omitted policy element, or a type other than tdx, is not marked. The
// launch security versioned chip endorsement key notice is separate and does
// not fill this one. The notice never shows the policy and never changes
// launch security.
func invalidLaunchSecurityTDXPolicy(domainXML string) bool {
	if strings.TrimSpace(domainXML) == "" {
		return false
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	tdx := false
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
				tdx = ok && launchSecurityTDXPolicyType(value)
			}
			if launchSecurityPolicyElement(stack) && tdx {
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
				tdx = false
			}
		}
	}
	return false
}

func launchSecurityTDXPolicyType(value string) bool {
	return strings.EqualFold(strings.TrimSpace(value), "tdx")
}
