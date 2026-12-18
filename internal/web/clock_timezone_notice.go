package web

import (
	"encoding/xml"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"
)

// invalidClockTimezone reports that a readable clock with offset timezone wrote
// timezone, but the value is empty or not letters, digits, underscore, dot,
// plus, hyphen, or slash. An omitted timezone, or any other offset, is not
// marked. The adjustment notice is separate and does not fill this one. The
// notice never shows the timezone and never changes the clock.
func invalidClockTimezone(domainXML string) bool {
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
			if clockTimezoneElement(stack) {
				offset, ok := attrValue(node.Attr, "offset")
				if !ok || !strings.EqualFold(strings.TrimSpace(offset), "timezone") {
					continue
				}
				value, ok := attrValue(node.Attr, "timezone")
				if !ok {
					continue
				}
				if !clockTimezoneValue(value) {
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

func clockTimezoneElement(stack []string) bool {
	return len(stack) >= 2 && stack[len(stack)-1] == "clock" && stack[len(stack)-2] == "domain"
}

func clockTimezoneValue(value string) bool {
	text := strings.TrimSpace(value)
	if text == "" {
		return false
	}
	for _, r := range text {
		if r > unicode.MaxASCII || !utf8.ValidRune(r) {
			return false
		}
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case r == '_' || r == '.' || r == '+' || r == '-' || r == '/':
		default:
			return false
		}
	}
	return true
}
