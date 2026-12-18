package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidLaunchSecurityIDBlock reports that a readable sev-snp
// launchSecurity element wrote idBlock, but the value is empty. An omitted
// idBlock element, or a type other than sev-snp, is not marked. The launch
// security guest workaround notice is separate and does not fill this one.
// The notice never shows the id block and never changes launch security.
func invalidLaunchSecurityIDBlock(domainXML string) bool {
	if strings.TrimSpace(domainXML) == "" {
		return false
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	snp := false
	var idBlockText strings.Builder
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
				snp = ok && launchSecurityIDBlockType(value)
			}
			if launchSecurityIDBlockElement(stack) && snp {
				idBlockText.Reset()
				reading = true
			}
		case xml.CharData:
			if reading && launchSecurityIDBlockElement(stack) {
				idBlockText.Write(node)
			}
		case xml.EndElement:
			if reading && launchSecurityIDBlockElement(stack) {
				if strings.TrimSpace(idBlockText.String()) == "" {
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

func launchSecurityIDBlockElement(stack []string) bool {
	return len(stack) == 3 && stack[0] == "domain" && stack[1] == "launchSecurity" && stack[2] == "idBlock"
}

func launchSecurityIDBlockType(value string) bool {
	return strings.EqualFold(strings.TrimSpace(value), "sev-snp")
}
