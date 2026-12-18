package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidLaunchSecurityKernelHashes reports that a readable sev or sev-snp
// launchSecurity element wrote kernelHashes, but the value is empty or not
// yes or no. An omitted kernelHashes attribute, or a type other than sev or
// sev-snp, is not marked. The launch security reduced physical bits notice is
// separate and does not fill this one. The notice never shows the switch and
// never changes launch security.
func invalidLaunchSecurityKernelHashes(domainXML string) bool {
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
				if !ok || !launchSecurityPolicyType(value) {
					continue
				}
				hashes, present := attrValue(node.Attr, "kernelHashes")
				if present && !yesNoText(hashes) {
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
