package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidOSShim reports that a readable os shim element is present, but its
// text is empty. An omitted shim element is not marked. The root device is
// separate and does not fill this one. The notice never shows the content and
// never changes the shim.
func invalidOSShim(domainXML string) bool {
	if strings.TrimSpace(domainXML) == "" {
		return false
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	var shimText strings.Builder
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
			if osShimElement(stack) {
				shimText.Reset()
				reading = true
			}
		case xml.CharData:
			if reading && osShimElement(stack) {
				shimText.Write(node)
			}
		case xml.EndElement:
			if reading && osShimElement(stack) {
				if strings.TrimSpace(shimText.String()) == "" {
					return true
				}
				reading = false
			}
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return false
			}
			stack = stack[:len(stack)-1]
		}
	}
	return false
}

func osShimElement(stack []string) bool {
	return len(stack) == 3 && stack[0] == "domain" && stack[1] == "os" && stack[2] == "shim"
}
