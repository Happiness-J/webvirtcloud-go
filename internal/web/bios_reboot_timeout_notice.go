package web

import (
	"encoding/xml"
	"io"
	"strconv"
	"strings"
)

// invalidBIOSRebootTimeout reports that a readable os bios wrote rebootTimeout,
// but the value is empty or is not an integer from -1 through 32767. An omitted
// bios element, or a missing rebootTimeout attribute, is not marked. The BIOS
// serial output notice is separate and does not fill this one. The notice never
// shows the timeout and never changes BIOS.
func invalidBIOSRebootTimeout(domainXML string) bool {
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
			if biosRebootTimeoutElement(stack) {
				value, ok := attrValue(node.Attr, "rebootTimeout")
				if ok && !biosRebootTimeoutValue(value) {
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

func biosRebootTimeoutElement(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-3] == "domain" && stack[len(stack)-2] == "os" && stack[len(stack)-1] == "bios"
}

func biosRebootTimeoutValue(value string) bool {
	text := strings.TrimSpace(value)
	number, err := strconv.ParseInt(text, 10, 64)
	if err != nil || number < -1 || number > 32767 {
		return false
	}
	return text == strconv.FormatInt(number, 10)
}
