package web

import (
	"encoding/xml"
	"io"
	"strconv"
	"strings"
)

// invalidBootMenuTimeout reports that a readable os bootmenu wrote a timeout
// attribute, but the value is empty or is not an integer from 0 to 65535. An
// omitted bootmenu element, or a missing timeout attribute, is not marked.
// The boot menu switch notice is separate and does not fill this one. The
// notice never shows the timeout and never changes the boot menu.
func invalidBootMenuTimeout(domainXML string) bool {
	if strings.TrimSpace(domainXML) == "" {
		return false
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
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
			if bootMenuTimeoutElement(stack) {
				value, ok := attrValue(node.Attr, "timeout")
				if ok && !bootMenuTimeoutValue(value) {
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
	return false
}

func bootMenuTimeoutElement(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-3] == "domain" && stack[len(stack)-2] == "os" && stack[len(stack)-1] == "bootmenu"
}

func bootMenuTimeoutValue(value string) bool {
	number, err := strconv.ParseUint(strings.TrimSpace(value), 10, 16)
	if err != nil {
		return false
	}
	return number <= 65535
}
