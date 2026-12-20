package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidOSRoot reports that a readable os root element is present, but
// its text is empty or is not an absolute path. An omitted root element is
// not marked. The initial ramdisk is separate and does not fill this one. The
// notice never shows the path and never changes the root device.
func invalidOSRoot(domainXML string) bool {
	if strings.TrimSpace(domainXML) == "" {
		return false
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	var rootText strings.Builder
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
			if osRootElement(stack) {
				rootText.Reset()
				reading = true
			}
		case xml.CharData:
			if reading && osRootElement(stack) {
				rootText.Write(node)
			}
		case xml.EndElement:
			if reading && osRootElement(stack) {
				if !absolutePathText(rootText.String()) {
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

func osRootElement(stack []string) bool {
	return len(stack) == 3 && stack[0] == "domain" && stack[1] == "os" && stack[2] == "root"
}
