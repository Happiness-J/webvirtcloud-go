package web

import (
	"encoding/xml"
	"io"
	"strings"
	"unicode"
)

// invalidLaunchSecurityQuoteGenerationPath reports that a readable tdx
// launchSecurity element wrote quoteGenerationService, but its path is empty
// or is not an absolute path. An omitted quoteGenerationService element, a
// missing path attribute, or a type other than tdx is not marked. The owner
// configuration notice is separate and does not fill this one. The notice
// never shows the path and never changes launch security.
func invalidLaunchSecurityQuoteGenerationPath(domainXML string) bool {
	if strings.TrimSpace(domainXML) == "" {
		return false
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	tdx := false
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
				tdx = ok && launchSecurityQuoteGenerationPathType(value)
			}
			if launchSecurityQuoteGenerationPathElement(stack) && tdx {
				value, ok := attrValue(node.Attr, "path")
				if ok && !absoluteQuoteGenerationPath(value) {
					return true
				}
			}
		case xml.EndElement:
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

func launchSecurityQuoteGenerationPathElement(stack []string) bool {
	return len(stack) == 3 && stack[0] == "domain" && stack[1] == "launchSecurity" && stack[2] == "quoteGenerationService"
}

func launchSecurityQuoteGenerationPathType(value string) bool {
	return strings.EqualFold(strings.TrimSpace(value), "tdx")
}

func absoluteQuoteGenerationPath(value string) bool {
	path := strings.TrimSpace(value)
	if path == "" {
		return false
	}
	if strings.HasPrefix(path, "/") || strings.HasPrefix(path, "\\") {
		return true
	}
	runes := []rune(path)
	if len(runes) >= 3 && unicode.IsLetter(runes[0]) && runes[1] == ':' && (runes[2] == '\\' || runes[2] == '/') {
		return true
	}
	return false
}
