package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidDeviceTree reports that a readable os dtb element is present, but
// its text is empty or is not an absolute path. An omitted dtb element is
// not marked. Kernel parameters are separate and do not fill this one. The
// notice never shows the path and never changes the device tree.
func invalidDeviceTree(domainXML string) bool {
	if strings.TrimSpace(domainXML) == "" {
		return false
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	var dtbText strings.Builder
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
			if deviceTreeElement(stack) {
				dtbText.Reset()
				reading = true
			}
		case xml.CharData:
			if reading && deviceTreeElement(stack) {
				dtbText.Write(node)
			}
		case xml.EndElement:
			if reading && deviceTreeElement(stack) {
				if !absolutePathText(dtbText.String()) {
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

func deviceTreeElement(stack []string) bool {
	return len(stack) == 3 && stack[0] == "domain" && stack[1] == "os" && stack[2] == "dtb"
}
